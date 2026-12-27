package consentiq_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	consentiq "github.com/iqworksai/consentiq-go"
	"github.com/iqworksai/consentiq-go/spec"
)

type call struct {
	method string
	url    string
	header http.Header
	body   []byte
}

type answer struct {
	status int
	body   string
	header map[string]string
	// hang blocks until the request's context ends, as a server that never answers would.
	hang bool
}

type fakeServer struct {
	mu      sync.Mutex
	calls   []call
	answers []answer
}

func (f *fakeServer) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	f.mu.Lock()
	f.calls = append(f.calls, call{r.Method, r.URL.String(), r.Header.Clone(), body})
	a := f.answers[0]
	if len(f.answers) > 1 {
		f.answers = f.answers[1:]
	}
	f.mu.Unlock()
	if a.hang {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}
	resp := &http.Response{StatusCode: a.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(a.body)), Request: r}
	for k, v := range a.header {
		resp.Header.Set(k, v)
	}
	return resp, nil
}

func (f *fakeServer) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func newClient(t *testing.T, answers ...answer) (*consentiq.Client, *fakeServer) {
	t.Helper()
	server := &fakeServer{answers: answers}
	client, err := consentiq.New(consentiq.Options{
		BaseURL:        "https://consent.example.com//",
		APIKey:         "iqk_test",
		IdentitySecret: "identity-secret",
		HTTPOptions: consentiq.HTTPOptions{
			HTTPClient: &http.Client{Transport: server},
			BaseDelay:  time.Millisecond,
			MaxDelay:   5 * time.Millisecond,
			Timeout:    50 * time.Millisecond,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return client, server
}

// Marshaling a generated model writes every required key, which makes a complete answer.
var collectOK = func() string {
	body, _ := json.Marshal(spec.CollectResponse{Success: true, ConsentID: "c_1", ProofHash: "p_1", Consent: &spec.CapturedConsent{ConsentMethod: "api", Decisions: spec.CapturedConsentDecisions{Purposes: []spec.CapturedPurposeDecision{}}}})
	return string(body)
}()

// consentPoint is a complete answer: Go writes a nil slice as null, which a required list refuses.
func consentPoint(token string) spec.ConsentPoint {
	items := []spec.ConsentPointItem{{ConsentItemID: "i1", Label: "Marketing", DataItems: []string{}}}
	return spec.ConsentPoint{
		Success: true, Token: token, ConsentItems: items, Languages: []spec.ConsentPointLanguage{},
		Content: spec.ConsentPointContent{ConsentItems: items, PersonalData: []string{}, Rights: []string{}},
	}
}

func recordInput() consentiq.RecordConsentInput {
	return consentiq.RecordConsentInput{Token: "cp_tok", Email: "person@example.com", Items: map[string]bool{"item_1": true}}
}

func asError(t *testing.T, err error) *consentiq.Error {
	t.Helper()
	var e *consentiq.Error
	if !errors.As(err, &e) {
		t.Fatalf("got %v, want a *consentiq.Error", err)
	}
	return e
}

func TestNewRequiresHTTPBaseURL(t *testing.T) {
	for _, base := range []string{"", "consent.example.com", "ftp://consent.example.com"} {
		if _, err := consentiq.New(consentiq.Options{BaseURL: base}); !errors.Is(err, consentiq.ErrInvalidArgument) {
			t.Errorf("New(%q) = %v, want ErrInvalidArgument", base, err)
		}
	}
}

func TestConsentPointsGet(t *testing.T) {
	fixture, _ := json.Marshal(consentPoint("a b"))
	client, server := newClient(t, answer{status: 200, body: string(fixture)}, answer{status: 200, body: string(fixture)})
	point, err := client.ConsentPoints.Get(context.Background(), "a b", &consentiq.GetConsentPointOptions{Lang: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if point.ConsentItems[0].ConsentItemID != "i1" {
		t.Errorf("consent items = %+v", point.ConsentItems)
	}
	if _, err := client.ConsentPoints.Get(context.Background(), "a b", nil); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"https://consent.example.com" + strings.Replace(spec.OperationGetConsentPoint.Path, "{token}", "a%20b", 1) + "?lang=hi",
		"https://consent.example.com" + strings.Replace(spec.OperationGetConsentPoint.Path, "{token}", "a%20b", 1),
	}
	for i, w := range want {
		if server.calls[i].url != w || server.calls[i].method != spec.OperationGetConsentPoint.Method {
			t.Errorf("call %d = %s %s, want %s", i, server.calls[i].method, server.calls[i].url, w)
		}
	}
	if ua := server.calls[0].header.Get("User-Agent"); ua != "consentiq-go/"+consentiq.SDKVersion {
		t.Errorf("User-Agent = %q", ua)
	}
}

func TestRecordSendsModeAPIKeyAndGeneratedKey(t *testing.T) {
	client, server := newClient(t, answer{status: 200, body: collectOK})
	result, err := client.Consents.Record(context.Background(), recordInput())
	if err != nil {
		t.Fatal(err)
	}
	if result.ConsentID != "c_1" || result.ProofHash != "p_1" || result.Replayed || result.Consent == nil {
		t.Errorf("result = %+v", result)
	}
	c := server.calls[0]
	if c.url != "https://consent.example.com"+spec.OperationRecordConsent.Path || c.method != spec.OperationRecordConsent.Method {
		t.Errorf("call = %s %s", c.method, c.url)
	}
	if c.header.Get("Authorization") != "Bearer iqk_test" || c.header.Get("Content-Type") != "application/json" {
		t.Errorf("headers = %v", c.header)
	}
	if !consentiq.ValidIdempotencyKey(c.header.Get(spec.IdempotencyHeader)) {
		t.Errorf("generated key %q is not valid", c.header.Get(spec.IdempotencyHeader))
	}
	var body map[string]any
	_ = json.Unmarshal(c.body, &body)
	if body["mode"] != "api" || body["token"] != "cp_tok" || body["email"] != "person@example.com" || body["phone"] != nil || body["refusal"] != nil {
		t.Errorf("body = %s", c.body)
	}
	if items, _ := body["consentItemConsents"].(map[string]any); items["item_1"] != true {
		t.Errorf("body = %s", c.body)
	}
}

func TestRecordSendsOptionalFieldsAndRefusalAndReportsReplay(t *testing.T) {
	client, server := newClient(t, answer{status: 200, body: `{"success":true,"consentId":"c_1","proofHash":"p_1"}`, header: map[string]string{spec.IdempotencyReplayedHeader: "true"}})
	result, err := client.Consents.Record(context.Background(), consentiq.RecordConsentInput{
		Token: "cp_tok", Phone: "+919876543210", PhoneCountry: "IN", Refusal: true, Channel: spec.ServerChannelIvr,
		EvidenceRef: "call-1", Lang: "hi", IdentityToken: "v2.1.ab", IdempotencyKey: "order-12345678",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Replayed || result.Consent != nil {
		t.Errorf("result = %+v", result)
	}
	c := server.calls[0]
	if c.header.Get(spec.IdempotencyHeader) != "order-12345678" {
		t.Errorf("key = %q", c.header.Get(spec.IdempotencyHeader))
	}
	var body map[string]any
	_ = json.Unmarshal(c.body, &body)
	want := map[string]any{"token": "cp_tok", "mode": "api", "phone": "+919876543210", "phoneCountry": "IN", "refusal": true, "channel": "ivr", "evidenceRef": "call-1", "lang": "hi", "identityToken": "v2.1.ab"}
	if len(body) != len(want) {
		t.Errorf("body = %s", c.body)
	}
	for k, v := range want {
		if body[k] != v {
			t.Errorf("body[%q] = %v, want %v", k, body[k], v)
		}
	}
}

func TestRecordRetriesWithTheSameKey(t *testing.T) {
	client, server := newClient(t,
		answer{status: 503, body: `{"errorCode":"SERVICE_UNAVAILABLE","detail":"busy"}`},
		answer{hang: true},
		answer{status: 429, body: `{"errorCode":"RATE_LIMITED"}`, header: map[string]string{"Retry-After": "0"}},
		answer{status: 200, body: collectOK},
	)
	if _, err := client.Consents.Record(context.Background(), recordInput()); err != nil {
		t.Fatal(err)
	}
	if len(server.calls) != 4 {
		t.Fatalf("calls = %d, want 4", len(server.calls))
	}
	key := server.calls[0].header.Get(spec.IdempotencyHeader)
	for i, c := range server.calls {
		if got := c.header.Get(spec.IdempotencyHeader); got != key {
			t.Errorf("call %d key = %q, want %q", i, got, key)
		}
		if string(c.body) != string(server.calls[0].body) {
			t.Errorf("call %d body changed", i)
		}
	}
}

func TestRecordTimeoutAfterSendMayHaveSucceeded(t *testing.T) {
	client, server := newClient(t, answer{hang: true})
	_, err := client.Consents.Record(context.Background(), recordInput())
	e := asError(t, err)
	if e.ErrorCode != consentiq.ErrorCodeTimeout || !e.MayHaveSucceeded || e.Status != 0 {
		t.Errorf("error = %+v", e)
	}
	if server.callCount() != 4 {
		t.Errorf("calls = %d, want 4 (one try and three retries)", server.callCount())
	}
	if e.IdempotencyKey == "" || e.IdempotencyKey != server.calls[0].header.Get(spec.IdempotencyHeader) {
		t.Errorf("error key %q is not the key sent", e.IdempotencyKey)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error does not unwrap to the deadline: %v", err)
	}
}

func TestRecordKeepsMayHaveSucceededAfterALostAnswer(t *testing.T) {
	client, _ := newClient(t,
		answer{hang: true},
		answer{status: 400, body: `{"errorCode":"VALIDATION_ERROR","detail":"bad"}`},
	)
	e := asError(t, func() error { _, err := client.Consents.Record(context.Background(), recordInput()); return err }())
	if e.Status != 400 || !e.MayHaveSucceeded {
		t.Errorf("error = %+v", e)
	}
}

func TestErrorMappingFromProblem(t *testing.T) {
	client, server := newClient(t, answer{status: 422, body: `{"success":false,"type":"about:blank","title":"Unprocessable","status":422,"detail":"email is not valid","error":"email is not valid","errorCode":"VALIDATION_ERROR","field":"email"}`})
	_, err := client.Consents.Record(context.Background(), recordInput())
	e := asError(t, err)
	if e.Status != 422 || e.ErrorCode != spec.ErrorCodeValidationError || e.Field != "email" || e.Message != "email is not valid" || e.MayHaveSucceeded {
		t.Errorf("error = %+v", e)
	}
	if e.Error() != "consentiq: email is not valid" || server.callCount() != 1 {
		t.Errorf("error %q after %d calls", e.Error(), server.callCount())
	}
}

func TestErrorWithoutProblemBody(t *testing.T) {
	client, server := newClient(t, answer{status: 502, body: "<html>Bad gateway</html>"})
	_, err := client.ConsentPoints.Get(context.Background(), "tok", nil)
	e := asError(t, err)
	if e.Status != 502 || e.ErrorCode != consentiq.ErrorCodeHTTPError || e.Message != "ConsentIQ answered 502" || !e.MayHaveSucceeded {
		t.Errorf("error = %+v", e)
	}
	if server.callCount() != 4 {
		t.Errorf("calls = %d, want 4", server.callCount())
	}
}

func TestConflictCodes(t *testing.T) {
	client, server := newClient(t, answer{status: 409, body: `{"errorCode":"CONFLICT","code":"idempotency_key_reused","detail":"reused"}`})
	_, err := client.Consents.Record(context.Background(), recordInput())
	e := asError(t, err)
	if e.ConflictCode != spec.ConflictCodeIdempotencyKeyReused || e.ErrorCode != spec.ErrorCodeConflict || e.MayHaveSucceeded || server.callCount() != 1 {
		t.Errorf("reused: error = %+v after %d calls", e, server.callCount())
	}

	client, server = newClient(t,
		answer{status: 409, body: `{"errorCode":"CONFLICT","code":"idempotency_in_progress"}`},
		answer{status: 200, body: collectOK},
	)
	if _, err := client.Consents.Record(context.Background(), recordInput()); err != nil || server.callCount() != 2 {
		t.Errorf("in progress: %v after %d calls", err, server.callCount())
	}

	client, _ = newClient(t, answer{status: 409, body: `{"errorCode":"CONFLICT","code":"idempotency_in_progress"}`})
	_, err = client.Consents.Record(context.Background(), recordInput())
	if e := asError(t, err); e.ConflictCode != spec.ConflictCodeIdempotencyInProgress || !e.MayHaveSucceeded {
		t.Errorf("in progress to the end: error = %+v", e)
	}
}

func TestInvalidSuccessIsReportedWithoutRetrying(t *testing.T) {
	for name, body := range map[string]string{
		"not JSON":         "OK",
		"missing proof":    `{"success":true,"consentId":"c_1"}`,
		"wrong field type": `{"success":true,"consentId":7,"proofHash":"p"}`,
		"too large":        `{"success":true,"consentId":"c_1","proofHash":"` + strings.Repeat("a", 10<<20) + `"}`,
	} {
		client, server := newClient(t, answer{status: 200, body: body})
		_, err := client.Consents.Record(context.Background(), recordInput())
		if e := asError(t, err); e.ErrorCode != consentiq.ErrorCodeInvalidResponse || !e.MayHaveSucceeded || e.IdempotencyKey == "" || server.callCount() != 1 {
			t.Errorf("%s: error = %v after %d calls", name, e, server.callCount())
		}
	}
}

func TestRequiredFieldsAreCheckedInNestedModels(t *testing.T) {
	var point map[string]any
	fixture, _ := json.Marshal(consentPoint("t"))
	_ = json.Unmarshal(fixture, &point)
	delete(point["consentItems"].([]any)[0].(map[string]any), "label")
	broken, _ := json.Marshal(point)
	client, server := newClient(t, answer{status: 200, body: string(broken)})
	_, err := client.ConsentPoints.Get(context.Background(), "t", nil)
	e := asError(t, err)
	if e.ErrorCode != consentiq.ErrorCodeInvalidResponse || !e.MayHaveSucceeded || !strings.Contains(e.Message, "consentItems[0].label") || server.callCount() != 1 {
		t.Errorf("error = %v after %d calls", e, server.callCount())
	}
}

func TestRequiredFieldsRefuseNullUnlessNullable(t *testing.T) {
	for name, c := range map[string]struct {
		body string
		ok   bool
	}{
		"null on a required string":      {`{"success":true,"consentId":null,"proofHash":"p"}`, false},
		"null on a required bool":        {`{"success":null,"consentId":"c","proofHash":"p"}`, false},
		"null in a nested required list": {`{"success":true,"consentId":"c","proofHash":"p","consent":{"consentMethod":"api","consentPageId":"cp","consentedAt":"x","decisions":{"purposes":null},"geoCountry":null,"privacyNotice":{"id":"n","version":null},"propertyKey":"k","regulationApplied":"r"}}`, false},
		"null where the spec allows it":  {`{"success":true,"consentId":"c","proofHash":"p","consent":{"consentMethod":"api","consentPageId":"cp","consentedAt":"x","decisions":{"purposes":[]},"geoCountry":null,"privacyNotice":{"id":"n","version":null},"propertyKey":"k","regulationApplied":"r"}}`, true},
	} {
		client, server := newClient(t, answer{status: 200, body: c.body})
		_, err := client.Consents.Record(context.Background(), recordInput())
		if c.ok {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if e := asError(t, err); e.ErrorCode != consentiq.ErrorCodeInvalidResponse || !e.MayHaveSucceeded || !strings.Contains(e.Message, "is null") || server.callCount() != 1 {
			t.Errorf("%s: error = %v after %d calls", name, e, server.callCount())
		}
	}
}

func TestAnOversizedRefusalIsRetriedByItsStatus(t *testing.T) {
	huge := `{"errorCode":"VALIDATION_ERROR","detail":"` + strings.Repeat("a", 10<<20) + `"}`
	client, server := newClient(t, answer{status: 503, body: huge}, answer{status: 200, body: collectOK})
	if _, err := client.Consents.Record(context.Background(), recordInput()); err != nil || server.callCount() != 2 {
		t.Errorf("503: %v after %d calls", err, server.callCount())
	}
	client, server = newClient(t, answer{status: 400, body: huge})
	_, err := client.Consents.Record(context.Background(), recordInput())
	if e := asError(t, err); e.ErrorCode != consentiq.ErrorCodeHTTPError || e.Status != 400 || e.Body != nil || server.callCount() != 1 {
		t.Errorf("400: error = %v after %d calls", e, server.callCount())
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	client, server := newClient(t, answer{status: 307, body: "", header: map[string]string{"Location": "https://elsewhere.example.net/collect"}})
	_, err := client.Consents.Record(context.Background(), recordInput())
	if e := asError(t, err); e.Status != 307 || e.ErrorCode != consentiq.ErrorCodeHTTPError || server.callCount() != 1 {
		t.Errorf("error = %v after %d calls", e, server.callCount())
	}
	for _, c := range server.calls {
		if !strings.HasPrefix(c.url, "https://consent.example.com/") {
			t.Errorf("followed the redirect to %s", c.url)
		}
	}
}

func TestOptionsAreValidated(t *testing.T) {
	bad := []consentiq.Options{
		{BaseURL: "https://consent.example.com", APIKey: "iqk_test\r\nX-Injected: 1"},
		{BaseURL: "https://consent.example.com", HTTPOptions: consentiq.HTTPOptions{Retries: consentiq.Retries(-1)}},
		{BaseURL: "https://consent.example.com", HTTPOptions: consentiq.HTTPOptions{Timeout: -time.Second}},
	}
	for i, options := range bad {
		if _, err := consentiq.New(options); !errors.Is(err, consentiq.ErrInvalidArgument) {
			t.Errorf("options %d: %v, want ErrInvalidArgument", i, err)
		}
	}
}

func TestSecretsAreRedacted(t *testing.T) {
	options := consentiq.Options{BaseURL: "https://consent.example.com", APIKey: "iqk_supersecret", IdentitySecret: "idsecret-value"}
	client, _ := consentiq.New(options)
	endpoint, _ := client.InboundWebhook("https://consent.example.com/inbound/ep", "inbound-signing-value")
	input := consentiq.IdentityTokenInput{Identifier: "person@example.com", ConsentPointToken: "t", Secret: "idsecret-value"}
	inboundOptions := consentiq.InboundWebhookOptions{URL: "https://consent.example.com/inbound/ep", Secret: "inbound-signing-value"}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{options, client, endpoint, input, inboundOptions, &options, *client, *endpoint} {
			out := fmt.Sprintf(format, value)
			for _, secret := range []string{"iqk_supersecret", "idsecret-value", "inbound-signing-value", "person@example.com"} {
				if strings.Contains(out, secret) {
					t.Errorf("%s of %T prints %q: %s", format, value, secret, out)
				}
			}
		}
	}
}

func TestRetriesCanBeTurnedOff(t *testing.T) {
	server := &fakeServer{answers: []answer{{status: 503, body: `{}`}}}
	client, _ := consentiq.New(consentiq.Options{BaseURL: "https://consent.example.com", HTTPOptions: consentiq.HTTPOptions{HTTPClient: &http.Client{Transport: server}, Retries: consentiq.Retries(0)}})
	if _, err := client.ConsentPoints.Get(context.Background(), "tok", nil); err == nil || server.callCount() != 1 {
		t.Errorf("%v after %d calls", err, server.callCount())
	}
}

func TestCanceledContextStopsRetrying(t *testing.T) {
	client, server := newClient(t, answer{status: 503, body: `{}`})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.ConsentPoints.Get(ctx, "tok", nil)
	if e := asError(t, err); e.ErrorCode != consentiq.ErrorCodeCanceled || !errors.Is(err, context.Canceled) {
		t.Errorf("error = %+v", e)
	}
	if server.callCount() > 1 {
		t.Errorf("calls = %d", server.callCount())
	}
}

func TestConsentPointsGetRefusesAnEmptyToken(t *testing.T) {
	client, server := newClient(t, answer{status: 200, body: `{}`})
	if _, err := client.ConsentPoints.Get(context.Background(), "", nil); !errors.Is(err, consentiq.ErrInvalidArgument) || server.callCount() != 0 {
		t.Errorf("%v after %d calls", err, server.callCount())
	}
}

func TestRecordRefusesBadInputBeforeSending(t *testing.T) {
	client, server := newClient(t, answer{status: 200, body: collectOK})
	bad := []consentiq.RecordConsentInput{
		{Token: "t", Items: map[string]bool{"a": true}},
		{Token: "t", Email: "a@b.co", Phone: "+919876543210", Items: map[string]bool{"a": true}},
		{Token: "t", Email: "a@b.co"},
		{Token: "t", Email: "a@b.co", Items: map[string]bool{"a": false}, Refusal: true},
		{Token: "t", Email: "a@b.co", Items: map[string]bool{"a": true}, IdempotencyKey: "short"},
		{Token: "t", Email: "a@b.co", Items: map[string]bool{"a": true}, IdempotencyKey: "has space 1234"},
	}
	for i, input := range bad {
		if _, err := client.Consents.Record(context.Background(), input); !errors.Is(err, consentiq.ErrInvalidArgument) {
			t.Errorf("input %d: %v, want ErrInvalidArgument", i, err)
		}
	}
	noKey, _ := consentiq.New(consentiq.Options{BaseURL: "https://consent.example.com"})
	if _, err := noKey.Consents.Record(context.Background(), recordInput()); !errors.Is(err, consentiq.ErrInvalidArgument) {
		t.Errorf("no API key: %v", err)
	}
	if server.callCount() != 0 {
		t.Errorf("sent %d requests", server.callCount())
	}
}

func TestStatusSignsAnIdentityToken(t *testing.T) {
	client, server := newClient(t, answer{status: 200, body: `{"success":true,"skip":true,"consentId":"c_1","redirectUrl":"https://shop.example.com/next?sig=1"}`})
	result, err := client.Consents.Status(context.Background(), consentiq.ConsentStatusInput{Token: "cp_tok", Identifier: " Person@Example.com", Redirect: "https://shop.example.com/next"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Skip || result.ConsentID != "c_1" || result.RedirectURL != "https://shop.example.com/next?sig=1" {
		t.Errorf("result = %+v", result)
	}
	c := server.calls[0]
	if c.url != "https://consent.example.com"+spec.OperationGetConsentStatus.Path || c.header.Get("Authorization") != "" {
		t.Errorf("call = %s, auth %q", c.url, c.header.Get("Authorization"))
	}
	var body struct{ Token, Identifier, IdentityToken, Redirect string }
	_ = json.Unmarshal(c.body, &body)
	if body.Identifier != " Person@Example.com" || body.Redirect != "https://shop.example.com/next" {
		t.Errorf("body = %s", c.body)
	}
	parts := strings.Split(body.IdentityToken, ".")
	mac := hmac.New(sha512.New, []byte("identity-secret"))
	mac.Write([]byte("person@example.com:cp_tok:" + parts[1]))
	if len(parts) != 3 || parts[0] != "v2" || parts[2] != hex.EncodeToString(mac.Sum(nil)) {
		t.Errorf("identity token = %q", body.IdentityToken)
	}
}

func TestStatusSendsAGivenTokenAndReadsABareAnswer(t *testing.T) {
	client, server := newClient(t, answer{status: 200, body: `{"success":true,"skip":false}`})
	result, err := client.Consents.Status(context.Background(), consentiq.ConsentStatusInput{Token: "cp_tok", Identifier: "+919876543210", IdentityToken: "v2.9.abc"})
	if err != nil || result.Skip || result.ConsentID != "" || result.RedirectURL != "" {
		t.Fatalf("%+v, %v", result, err)
	}
	var body map[string]any
	_ = json.Unmarshal(server.calls[0].body, &body)
	if body["identityToken"] != "v2.9.abc" || body["redirect"] != nil {
		t.Errorf("body = %s", server.calls[0].body)
	}
}

func TestStatusNeedsASecretOrAToken(t *testing.T) {
	client, _ := consentiq.New(consentiq.Options{BaseURL: "https://consent.example.com"})
	if _, err := client.Consents.Status(context.Background(), consentiq.ConsentStatusInput{Token: "t", Identifier: "a@b.co"}); !errors.Is(err, consentiq.ErrInvalidArgument) {
		t.Errorf("%v, want ErrInvalidArgument", err)
	}
}

func TestInboundWebhookSignsEveryAttemptAndKeepsTheEventID(t *testing.T) {
	client, server := newClient(t,
		answer{status: 503, body: `{}`},
		answer{status: 202, body: `{"success":true,"event_id":"ev_srv","status":"accepted","duplicate":true}`},
	)
	endpoint, err := client.InboundWebhook("https://consent.example.com/inbound/ep_1", "inbound-secret")
	if err != nil {
		t.Fatal(err)
	}
	result, err := endpoint.AssertConsent(context.Background(), consentiq.InboundConsentInput{
		Identifier: spec.InboundIdentifier{Type: spec.IdentifierTypeEmail, Value: "person@example.com"},
		Decisions:  map[string]bool{"item_1": true},
		EventID:    "crm-event-123",
		OccurredAt: time.Date(2026, 1, 2, 3, 4, 5, 6e6, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.EventID != "crm-event-123" || result.ID != "ev_srv" || result.Status != spec.InboundStatusAccepted || !result.Duplicate {
		t.Errorf("result = %+v", result)
	}
	for i, c := range server.calls {
		if c.url != "https://consent.example.com/inbound/ep_1" || string(c.body) != string(server.calls[0].body) {
			t.Errorf("call %d = %s %s", i, c.url, c.body)
		}
		event, err := consentiq.VerifyWebhook(c.body, c.header, "inbound-secret", nil)
		if err != nil || event.Type != string(spec.InboundEventTypeConsentAsserted) {
			t.Errorf("call %d does not verify: %v", i, err)
		}
	}
	var body map[string]any
	_ = json.Unmarshal(server.calls[0].body, &body)
	if body["event_id"] != "crm-event-123" || body["occurred_at"] != "2026-01-02T03:04:05.006Z" {
		t.Errorf("body = %s", server.calls[0].body)
	}
}

func TestInboundWebhookGeneratesAnEventIDAndUpdatesADsr(t *testing.T) {
	server := &fakeServer{answers: []answer{{status: 200, body: `{"success":true,"event_id":"ev_srv","status":"applied"}`}}}
	endpoint, err := consentiq.NewInboundWebhook(consentiq.InboundWebhookOptions{URL: "https://consent.example.com/inbound/ep_1", Secret: "s", HTTPOptions: consentiq.HTTPOptions{HTTPClient: &http.Client{Transport: server}}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := endpoint.UpdateDsrStatus(context.Background(), consentiq.InboundDsrStatusInput{RequestID: "DSR-0042", Status: spec.InboundDsrStatusCompleted})
	if err != nil || result.Duplicate || result.Status != spec.InboundStatusApplied || !consentiq.ValidIdempotencyKey(result.EventID) {
		t.Fatalf("%+v, %v", result, err)
	}
	var body map[string]any
	_ = json.Unmarshal(server.calls[0].body, &body)
	if body["type"] != "dsr.status_update" || body["request_id"] != "DSR-0042" || body["status"] != "Completed" || body["event_id"] != result.EventID || body["occurred_at"] == nil {
		t.Errorf("body = %s", server.calls[0].body)
	}
}

func TestInboundWebhookRefusesABadURLOrEmptySecret(t *testing.T) {
	if _, err := consentiq.NewInboundWebhook(consentiq.InboundWebhookOptions{URL: "consent.example.com", Secret: "s"}); !errors.Is(err, consentiq.ErrInvalidArgument) {
		t.Errorf("bad url: %v", err)
	}
	if _, err := consentiq.NewInboundWebhook(consentiq.InboundWebhookOptions{URL: "https://consent.example.com/x"}); !errors.Is(err, consentiq.ErrEmptySecret) {
		t.Errorf("empty secret: %v", err)
	}
}
