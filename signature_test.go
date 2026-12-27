package consentiq_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	consentiq "github.com/iqworksai/consentiq-go"
	"github.com/iqworksai/consentiq-go/spec"
)

func TestEmptySecretIsRefusedEverywhere(t *testing.T) {
	if _, err := consentiq.SignWebhookPayload([]byte("{}"), "", time.Time{}); !errors.Is(err, consentiq.ErrEmptySecret) {
		t.Errorf("SignWebhookPayload: %v", err)
	}
	header := http.Header{}
	header.Set(spec.SignatureHeader, "t=1,v1=00")
	if _, err := consentiq.VerifyWebhook([]byte("{}"), header, "", nil); !errors.Is(err, consentiq.ErrEmptySecret) {
		t.Errorf("VerifyWebhook: %v", err)
	}
	if _, err := consentiq.SignIdentityToken(consentiq.IdentityTokenInput{Identifier: "a@b.co", ConsentPointToken: "t"}); !errors.Is(err, consentiq.ErrEmptySecret) {
		t.Errorf("SignIdentityToken: %v", err)
	}
	if !errors.Is(consentiq.ErrEmptySecret, consentiq.ErrInvalidArgument) {
		t.Error("ErrEmptySecret does not wrap ErrInvalidArgument")
	}
}

func TestVerifyWebhookAgainstTheRealClockAndReadsEventData(t *testing.T) {
	body := []byte(`{"version":"2026-09-10","id":"evt_1","type":"consent.updated","delivery":{"id":"d1","subscription_id":"s1"},"data":{"consent_record_id":"r1","decisions":{"purposes":[{"consent_item_id":"i1","label":"Marketing","status":"granted","is_required":false}],"categories":[],"channels":[]},"proof":{"hash":"h","previous_hash":null}}}`)
	signature, err := consentiq.SignWebhookPayload(body, "whsec", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	header := http.Header{}
	header.Set(strings.ToLower(spec.SignatureHeader), signature)
	event, err := consentiq.VerifyWebhook(body, header, "whsec", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !event.IsConsentEvent() || event.IsDsrEvent() || string(event.Raw) != string(body) {
		t.Errorf("event = %+v", event)
	}
	consent, err := event.ConsentEvent()
	if err != nil || consent.Delivery.SubscriptionID != "s1" {
		t.Fatalf("consent = %+v, %v", consent, err)
	}
	data := consent.Data
	if data.ConsentRecordID != "r1" || data.Decisions.Purposes[0].ConsentItemID != "i1" || data.Proof.PreviousHash != nil {
		t.Errorf("data = %+v", data)
	}
}

func TestVerifyWebhookToleranceOption(t *testing.T) {
	body := []byte(`{"type":"dsr.created","data":{"request_id":"DSR-1","country":null}}`)
	signature, _ := consentiq.SignWebhookPayload(body, "whsec", time.Unix(1000, 0))
	header := http.Header{spec.SignatureHeader: {signature}}
	now := time.Unix(1000+60, 0)
	if _, err := consentiq.VerifyWebhook(body, header, "whsec", &consentiq.VerifyOptions{Now: now, Tolerance: 30 * time.Second}); err == nil {
		t.Error("verified outside a 30 second tolerance")
	}
	event, err := consentiq.VerifyWebhook(body, header, "whsec", &consentiq.VerifyOptions{Now: now})
	if err != nil || !event.IsDsrEvent() {
		t.Fatalf("%v", err)
	}
	if dsr, err := event.DsrEvent(); err != nil || dsr.Data.RequestID == nil || *dsr.Data.RequestID != "DSR-1" || dsr.Data.Country != nil {
		t.Errorf("dsr = %+v, %v", dsr, err)
	}
}

func TestVerifyWebhookRefusesANullType(t *testing.T) {
	body := []byte(`{"type":null}`)
	signature, _ := consentiq.SignWebhookPayload(body, "whsec", time.Unix(1000, 0))
	header := http.Header{spec.SignatureHeader: {signature}}
	_, err := consentiq.VerifyWebhook(body, header, "whsec", &consentiq.VerifyOptions{Now: time.Unix(1000, 0)})
	var verr *consentiq.WebhookVerificationError
	if !errors.As(err, &verr) || verr.Reason != spec.WebhookVerificationFailureInvalidPayload {
		t.Errorf("%v, want invalid_payload", err)
	}
}

func TestSignIdentityTokenTTL(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	token, err := consentiq.SignIdentityToken(consentiq.IdentityTokenInput{Identifier: "+919876543210", ConsentPointToken: "t", Secret: "s", TTL: time.Hour, Now: now})
	if err != nil || strings.Split(token, ".")[1] != strconv.FormatInt(now.Unix()+3600, 10) {
		t.Errorf("%q, %v", token, err)
	}
	token, err = consentiq.SignIdentityToken(consentiq.IdentityTokenInput{Identifier: "a@b.co", ConsentPointToken: "t", Secret: "s", Now: now})
	if err != nil || strings.Split(token, ".")[1] != strconv.FormatInt(now.Unix()+600, 10) {
		t.Errorf("default TTL: %q, %v", token, err)
	}
	for _, ttl := range []time.Duration{-time.Second, time.Hour + time.Second, 1500 * time.Millisecond} {
		if _, err := consentiq.SignIdentityToken(consentiq.IdentityTokenInput{Identifier: "a@b.co", ConsentPointToken: "t", Secret: "s", TTL: ttl}); !errors.Is(err, consentiq.ErrInvalidArgument) {
			t.Errorf("TTL %v: %v", ttl, err)
		}
	}
	if _, err := consentiq.SignIdentityToken(consentiq.IdentityTokenInput{Identifier: "nobody@intranet", ConsentPointToken: "t", Secret: "s"}); !errors.Is(err, consentiq.ErrInvalidArgument) {
		t.Errorf("bad identifier: %v", err)
	}
}

func TestWebhookModelsKeepUnknownFieldsAndValues(t *testing.T) {
	body := []byte(`{"version":"2026-09-10","id":"evt_1","type":"consent.renamed","later_field":{"x":1},"delivery":{"id":"d1","subscription_id":"s1","attempt":3},"data":{"consent_record_id":"r1","new_thing":[1,2],"decisions":{"purposes":[{"consent_item_id":"i1","status":"paused","is_required":false,"label":null}],"categories":[],"channels":[]},"changed":{"categories":[],"channels":[]},"proof":{"hash":"h","previous_hash":null}}}`)
	signature, _ := consentiq.SignWebhookPayload(body, "whsec", time.Unix(1000, 0))
	event, err := consentiq.VerifyWebhook(body, http.Header{spec.SignatureHeader: {signature}}, "whsec", &consentiq.VerifyOptions{Now: time.Unix(1000, 0)})
	if err != nil {
		t.Fatal(err)
	}
	consent, err := event.ConsentEvent()
	if err != nil {
		t.Fatal(err)
	}
	if consent.Type != "consent.renamed" || consent.Data.Decisions.Purposes[0].Status != "paused" {
		t.Errorf("consent = %+v", consent)
	}
	if string(consent.AdditionalProperties["later_field"]) != `{"x":1}` || string(consent.Delivery.AdditionalProperties["attempt"]) != "3" || string(consent.Data.AdditionalProperties["new_thing"]) != "[1,2]" {
		t.Errorf("unknown fields lost: %v %v %v", consent.AdditionalProperties, consent.Delivery.AdditionalProperties, consent.Data.AdditionalProperties)
	}
	out, err := json.Marshal(consent)
	if err != nil {
		t.Fatal(err)
	}
	var again spec.ConsentWebhookEvent
	if err := json.Unmarshal(out, &again); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&again, consent) {
		t.Errorf("round trip changed the event:\n%+v\n%+v", again, *consent)
	}
	var original, rewritten map[string]any
	_ = json.Unmarshal(body, &original)
	_ = json.Unmarshal(out, &rewritten)
	for _, key := range []string{"later_field", "id", "type", "version"} {
		if !reflect.DeepEqual(original[key], rewritten[key]) {
			t.Errorf("%s: %v became %v", key, original[key], rewritten[key])
		}
	}
}

func TestConsentPointKeepsUnknownFieldsAndEnumValues(t *testing.T) {
	var point spec.ConsentPoint
	if err := json.Unmarshal([]byte(`{"success":true,"token":"t","consentVariant":"teen","dir":"ttb","identifierType":"aadhaar","futureFlag":true}`), &point); err != nil {
		t.Fatal(err)
	}
	if point.ConsentVariant != "teen" || point.Dir != "ttb" || point.IdentifierType != "aadhaar" || string(point.AdditionalProperties["futureFlag"]) != "true" {
		t.Errorf("point = %+v", point)
	}
	out, _ := json.Marshal(point)
	var again spec.ConsentPoint
	if err := json.Unmarshal(out, &again); err != nil || !reflect.DeepEqual(again, point) {
		t.Errorf("round trip: %v\n%+v\n%+v", err, again, point)
	}
}

func TestTestAndGenericEvents(t *testing.T) {
	body := []byte(`{"version":"2026-09-10","id":"evt_t","type":"webhook.test","occurred_at":"x","organization_id":"o","source":"iqworks","delivery":{"id":"d1","subscription_id":"s1"},"data":{"consent_record_id":"r1","extra":1}}`)
	signature, _ := consentiq.SignWebhookPayload(body, "whsec", time.Unix(1000, 0))
	event, err := consentiq.VerifyWebhook(body, http.Header{spec.SignatureHeader: {signature}}, "whsec", &consentiq.VerifyOptions{Now: time.Unix(1000, 0)})
	if err != nil || !event.IsTestEvent() || event.IsConsentEvent() {
		t.Fatalf("%+v, %v", event, err)
	}
	test, err := event.TestEvent()
	if err != nil || test.Data.ConsentRecordID == nil || *test.Data.ConsentRecordID != "r1" || string(test.Data.AdditionalProperties["extra"]) != "1" {
		t.Errorf("test = %+v, %v", test, err)
	}
	generic, err := event.Event()
	if err != nil || generic.Type != "webhook.test" || generic.Data["consent_record_id"] != "r1" || generic.Delivery == nil || generic.Delivery.SubscriptionID == nil || *generic.Delivery.SubscriptionID != "s1" {
		t.Errorf("generic = %+v, %v", generic, err)
	}
}

func TestMismatchedAccessorsReturnNil(t *testing.T) {
	body := []byte(`{"id":"evt_9","type":"dsr.created","data":{}}`)
	signature, _ := consentiq.SignWebhookPayload(body, "whsec", time.Unix(1000, 0))
	event, err := consentiq.VerifyWebhook(body, http.Header{spec.SignatureHeader: {signature}}, "whsec", &consentiq.VerifyOptions{Now: time.Unix(1000, 0)})
	if err != nil || event.ID != "evt_9" {
		t.Fatalf("%+v, %v", event, err)
	}
	if consent, err := event.ConsentEvent(); consent != nil || err != nil {
		t.Errorf("ConsentEvent on a DSR event = %v, %v", consent, err)
	}
	if test, err := event.TestEvent(); test != nil || err != nil {
		t.Errorf("TestEvent on a DSR event = %v, %v", test, err)
	}
	if dsr, err := event.DsrEvent(); dsr == nil || err != nil {
		t.Errorf("DsrEvent = %v, %v", dsr, err)
	}
}

func TestVerifyWebhookRefusesABadTolerance(t *testing.T) {
	for _, tolerance := range []time.Duration{-time.Second, 1500 * time.Millisecond} {
		if _, err := consentiq.VerifyWebhook([]byte("{}"), http.Header{}, "whsec", &consentiq.VerifyOptions{Tolerance: tolerance}); !errors.Is(err, consentiq.ErrInvalidArgument) {
			t.Errorf("Tolerance %v: %v", tolerance, err)
		}
	}
}

func TestNormalizeIdentifierLowercasesAndTrimsAsJavaScript(t *testing.T) {
	cases := map[string]string{
		"ΣΑΣ@b.gr":                 "σας@b.gr",
		"ΑΣ\u0301@b.gr":            "ας\u0301@b.gr",
		"\u2029user@example.com\t": "user@example.com",
		"\u3000User@Example.com":   "user@example.com",
	}
	for input, want := range cases {
		if got, err := consentiq.NormalizeIdentifier(input); err != nil || got != want {
			t.Errorf("NormalizeIdentifier(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
}
