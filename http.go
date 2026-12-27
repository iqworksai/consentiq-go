package consentiq

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iqworksai/consentiq-go/spec"
)

const (
	defaultTimeout   = 10 * time.Second
	defaultRetries   = 3
	defaultBaseDelay = 500 * time.Millisecond
	defaultMaxDelay  = 30 * time.Second
	// maxResponseBytes caps what is read of any answer; ConsentIQ's largest is far smaller.
	maxResponseBytes = 10 << 20
)

// Retries returns a pointer to n, for HTTPOptions.Retries: consentiq.Retries(0) turns retries off.
func Retries(n int) *int {
	return &n
}

// HTTPOptions tunes how requests are sent and retried. The zero value uses the defaults.
type HTTPOptions struct {
	// HTTPClient sends the requests. Nil means a client of its own with no overall timeout, since
	// Timeout applies per attempt. The SDK uses a copy that never follows a redirect, so a 3xx is
	// returned as an error and credentials never go to another host.
	HTTPClient *http.Client
	// Timeout is the per-attempt timeout. Zero means 10 seconds.
	Timeout time.Duration
	// Retries is how many times to retry after the first attempt. Nil means 3; set it with
	// consentiq.Retries(n), where Retries(0) means no retries. A negative value is refused.
	Retries *int
	// BaseDelay is the first backoff, doubled each retry. Zero means 500 milliseconds.
	BaseDelay time.Duration
	// MaxDelay caps any one wait, including a server's Retry-After. Zero means 30 seconds.
	MaxDelay time.Duration
}

type transport struct {
	client    *http.Client
	timeout   time.Duration
	retries   int
	baseDelay time.Duration
	maxDelay  time.Duration
}

func newTransport(o HTTPOptions) (*transport, error) {
	if o.Timeout < 0 || o.BaseDelay < 0 || o.MaxDelay < 0 {
		return nil, invalidArgument("Timeout, BaseDelay and MaxDelay must not be negative")
	}
	if o.Retries != nil && *o.Retries < 0 {
		return nil, invalidArgument("Retries must not be negative")
	}
	client := http.Client{}
	if o.HTTPClient != nil {
		client = *o.HTTPClient
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	t := &transport{client: &client, timeout: o.Timeout, retries: defaultRetries, baseDelay: o.BaseDelay, maxDelay: o.MaxDelay}
	if o.Retries != nil {
		t.retries = *o.Retries
	}
	if t.timeout == 0 {
		t.timeout = defaultTimeout
	}
	if t.baseDelay == 0 {
		t.baseDelay = defaultBaseDelay
	}
	if t.maxDelay == 0 {
		t.maxDelay = defaultMaxDelay
	}
	return t, nil
}

type request struct {
	method string
	url    string
	// headers is rebuilt for every attempt, so a signed request carries a fresh timestamp.
	headers func() (map[string]string, error)
	body    []byte
	// idempotencyKey is sent as Idempotency-Key, and put on any error so the caller can repeat the
	// request safely.
	idempotencyKey string
}

var retryStatuses = map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}

func (t *transport) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter >= 0 {
		return min(retryAfter, t.maxDelay)
	}
	exponential := float64(t.baseDelay) * math.Pow(2, float64(attempt))
	jittered := exponential/2 + mathrand.Float64()*(exponential/2)
	return time.Duration(min(jittered, float64(t.maxDelay)))
}

func retryAfter(h http.Header) time.Duration {
	value := strings.TrimSpace(h.Get("Retry-After"))
	if value == "" {
		return -1
	}
	if retryAfterSeconds.MatchString(value) {
		// Capped before the conversion, which overflows past about 292 years.
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds > maxRetryAfterSeconds {
			seconds = maxRetryAfterSeconds
		}
		return time.Duration(seconds) * time.Second
	}
	when, err := http.ParseTime(value)
	if err != nil {
		return -1
	}
	return max(time.Until(when), 0)
}

const maxRetryAfterSeconds = 365 * 24 * 60 * 60

// Retry-After is delta-seconds, digits only, or an HTTP date; anything else is ignored.
var retryAfterSeconds = regexp.MustCompile(`^[0-9]+$`)

// Every ConsentIQ answer is a JSON object; anything else, such as a proxy's page, is not.
func isJSONObject(body []byte) bool {
	var fields map[string]json.RawMessage
	return json.Unmarshal(body, &fields) == nil && fields != nil
}

// send makes the request, retrying network failures, timeouts and transient statuses with the same
// request: every request this SDK sends is safe to repeat (a read, a consent save carrying an
// Idempotency-Key, or an inbound event carrying its event_id). A success is decoded into out.
func (t *transport) send(ctx context.Context, req request, out any) (http.Header, error) {
	var lastErr *Error
	wait := time.Duration(-1)
	// Kept across attempts: a refusal that follows a lost answer does not undo what that attempt did.
	mayHaveSucceeded := false
	for attempt := 0; attempt <= t.retries; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(t.backoff(attempt-1, wait))
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, t.canceled(ctx, mayHaveSucceeded, req.idempotencyKey)
			case <-timer.C:
			}
		}
		status, header, body, tooLarge, err := t.attempt(ctx, req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, t.canceled(ctx, true, req.idempotencyKey)
			}
			var built *Error
			if errors.As(err, &built) {
				return nil, built
			}
			mayHaveSucceeded = true
			lastErr = &Error{Message: "could not reach ConsentIQ", ErrorCode: ErrorCodeNetworkError, MayHaveSucceeded: true, IdempotencyKey: req.idempotencyKey, cause: err}
			var netErr net.Error
			if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
				lastErr.Message, lastErr.ErrorCode = "ConsentIQ did not answer in time", ErrorCodeTimeout
			}
			wait = -1
			continue
		}

		if status >= 200 && status < 300 {
			// Not retried: the request was handled, and asking again would get the same answer.
			invalid := func(message string) error {
				return &Error{Message: message, Status: status, ErrorCode: ErrorCodeInvalidResponse, Body: body, MayHaveSucceeded: true, IdempotencyKey: req.idempotencyKey}
			}
			switch {
			case tooLarge:
				return nil, invalid("ConsentIQ's answer is larger than the SDK reads")
			case !isJSONObject(body) || json.Unmarshal(body, out) != nil:
				return nil, invalid("ConsentIQ answered with something other than the expected JSON")
			}
			if field := missingRequired(body, reflect.TypeOf(out)); field != "" {
				return nil, invalid("ConsentIQ's answer does not match the spec: " + field)
			}
			return header, nil
		}

		if tooLarge {
			// Not read as a problem body; the status alone decides the code and whether to retry.
			body = nil
		}
		e := errorFromResponse(status, body, false, req.idempotencyKey)
		inProgress := status == http.StatusConflict && e.ConflictCode == spec.ConflictCodeIdempotencyInProgress
		if status >= 500 || inProgress {
			mayHaveSucceeded = true
		}
		e.MayHaveSucceeded = mayHaveSucceeded
		if !inProgress && !retryStatuses[status] {
			return nil, e
		}
		lastErr = e
		wait = retryAfter(header)
	}
	return nil, lastErr
}

func (t *transport) canceled(ctx context.Context, mayHaveSucceeded bool, idempotencyKey string) *Error {
	return &Error{Message: "the request was canceled: " + ctx.Err().Error(), ErrorCode: ErrorCodeCanceled, MayHaveSucceeded: mayHaveSucceeded, IdempotencyKey: idempotencyKey, cause: ctx.Err()}
}

func (t *transport) attempt(parent context.Context, req request) (status int, header http.Header, body []byte, tooLarge bool, err error) {
	ctx, cancel := context.WithTimeout(parent, t.timeout)
	defer cancel()
	var payload io.Reader
	if req.body != nil {
		payload = bytes.NewReader(req.body)
	}
	r, err := http.NewRequestWithContext(ctx, req.method, req.url, payload)
	if err != nil {
		return 0, nil, nil, false, &Error{Message: "could not build the request: " + err.Error(), ErrorCode: ErrorCodeNetworkError, IdempotencyKey: req.idempotencyKey, cause: err}
	}
	r.Header.Set("Accept", "application/json")
	r.Header.Set("User-Agent", "consentiq-go/"+SDKVersion)
	if req.body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if req.idempotencyKey != "" {
		r.Header.Set(spec.IdempotencyHeader, req.idempotencyKey)
	}
	if req.headers != nil {
		extra, err := req.headers()
		if err != nil {
			return 0, nil, nil, false, &Error{Message: err.Error(), ErrorCode: ErrorCodeNetworkError, IdempotencyKey: req.idempotencyKey, cause: err}
		}
		for name, value := range extra {
			r.Header.Set(name, value)
		}
	}
	resp, err := t.client.Do(r)
	if err != nil {
		return 0, nil, nil, false, err
	}
	defer resp.Body.Close()
	// Inside the attempt: the connection can also drop or time out while the body arrives.
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return 0, nil, nil, false, err
	}
	if len(data) > maxResponseBytes {
		return resp.StatusCode, resp.Header, data[:maxResponseBytes], true, nil
	}
	return resp.StatusCode, resp.Header, data, false, nil
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("consentiq: no randomness available: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	s := hex.EncodeToString(b[:])
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
