package consentiq

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iqworksai/consentiq-go/spec"
)

var (
	signatureTimestamp = regexp.MustCompile(`^[0-9]{1,12}$`)
)

func webhookMAC(secret, timestamp string, body []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return mac.Sum(nil)
}

// headerValue reads a header sent more than once as its values joined with ", ", in the order
// received. A map built by hand may not use the canonical key, so other spellings are read too.
func headerValue(header http.Header, name string) string {
	values := append([]string(nil), header.Values(name)...)
	canonical := http.CanonicalHeaderKey(name)
	keys := make([]string, 0, len(header))
	for key := range header {
		if key != canonical && strings.EqualFold(key, name) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		values = append(values, header[key]...)
	}
	return strings.Join(values, ", ")
}

// SignWebhookPayload returns the X-IQWorks-Signature value for a body:
// t=<unix seconds>,v1=<hex HMAC-SHA256 of "<t>.<body>">. A zero timestamp means the current time.
func SignWebhookPayload(rawBody []byte, secret string, timestamp time.Time) (string, error) {
	if secret == "" {
		return "", ErrEmptySecret
	}
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	t := strconv.FormatInt(timestamp.Unix(), 10)
	return "t=" + t + ",v1=" + hex.EncodeToString(webhookMAC(secret, t, rawBody)), nil
}

const signatureHexLength = sha256.Size * 2

// parseSignature reads the header as the server does: split on commas, trim each part, and let the
// first "=" separate key from value. t is the last t; every v1 of exactly 64 hex characters is a
// candidate, and any other v1 is ignored.
func parseSignature(header string) (timestamp string, candidates [][]byte, ok bool) {
	for _, piece := range strings.Split(header, ",") {
		piece = strings.TrimFunc(piece, isJSSpace)
		eq := strings.Index(piece, "=")
		if eq <= 0 {
			continue
		}
		key, value := strings.TrimFunc(piece[:eq], isJSSpace), strings.TrimFunc(piece[eq+1:], isJSSpace)
		switch key {
		case "t":
			timestamp = value
		case "v1":
			if len(value) == signatureHexLength {
				if decoded, err := hex.DecodeString(value); err == nil {
					candidates = append(candidates, decoded)
				}
			}
		}
	}
	if !signatureTimestamp.MatchString(timestamp) || len(candidates) == 0 {
		return "", nil, false
	}
	return timestamp, candidates, true
}

// VerifyOptions tunes VerifyWebhook. The zero value checks against the current time with the
// default tolerance of 300 seconds.
type VerifyOptions struct {
	// Tolerance is how far the signature timestamp may be from Now, either way, in whole seconds.
	// Zero means the default; a negative or fractional value is refused.
	Tolerance time.Duration
	// Now is the time to check the timestamp against. Zero means the current time.
	Now time.Time
}

// VerifyWebhook checks a webhook from ConsentIQ against its subscription's signing secret and
// returns the parsed event. Pass the raw request bytes: the signature covers them, so a body parsed
// and re-serialized first will not verify. It returns ErrEmptySecret when the secret is empty, and a
// *WebhookVerificationError with a Reason when the webhook does not verify.
func VerifyWebhook(rawBody []byte, header http.Header, secret string, options *VerifyOptions) (*VerifiedWebhook, error) {
	if secret == "" {
		return nil, ErrEmptySecret
	}
	var opts VerifyOptions
	if options != nil {
		opts = *options
	}
	if opts.Tolerance < 0 || opts.Tolerance%time.Second != 0 {
		return nil, invalidArgument("Tolerance must be a whole number of seconds, zero or more")
	}
	value := headerValue(header, spec.SignatureHeader)
	if value == "" {
		return nil, &WebhookVerificationError{spec.WebhookVerificationFailureMissingSignature, "the " + spec.SignatureHeader + " header is missing"}
	}
	timestamp, candidates, ok := parseSignature(value)
	if !ok {
		return nil, &WebhookVerificationError{spec.WebhookVerificationFailureMalformedSignature, "the " + spec.SignatureHeader + " header has no t of 1 to 12 digits or no v1 of 64 hex characters"}
	}

	tolerance := opts.Tolerance
	if tolerance == 0 {
		tolerance = spec.SignatureToleranceSeconds * time.Second
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	t, _ := strconv.ParseInt(timestamp, 10, 64)
	drift := now.Unix() - t
	if drift < 0 {
		drift = -drift
	}
	if drift > int64(tolerance/time.Second) {
		return nil, &WebhookVerificationError{spec.WebhookVerificationFailureTimestampOutOfTolerance, "the signature timestamp is too far from now"}
	}

	expected := webhookMAC(secret, timestamp, rawBody)
	matched := 0
	// Every candidate is compared, so the time taken does not say which one matched.
	for _, candidate := range candidates {
		matched |= subtle.ConstantTimeCompare(candidate, expected)
	}
	if matched != 1 {
		return nil, &WebhookVerificationError{spec.WebhookVerificationFailureSignatureMismatch, "the signature does not match this body and secret"}
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(rawBody, &fields); err != nil || fields == nil {
		return nil, &WebhookVerificationError{spec.WebhookVerificationFailureInvalidPayload, "the body is not a JSON object"}
	}
	var eventType string
	if raw, found := fields["type"]; !found || len(raw) == 0 || raw[0] != '"' || json.Unmarshal(raw, &eventType) != nil {
		return nil, &WebhookVerificationError{spec.WebhookVerificationFailureInvalidPayload, "the body is not a ConsentIQ event"}
	}
	var id string
	if raw, found := fields["id"]; found && len(raw) > 0 && raw[0] == '"' {
		_ = json.Unmarshal(raw, &id)
	}
	return &VerifiedWebhook{Type: eventType, ID: id, Raw: append([]byte(nil), rawBody...)}, nil
}
