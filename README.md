# consentiq-go

Server-side Go SDK for ConsentIQ. Record consent from your backend, check whether a person already
consented, send events from your own systems through an inbound webhook, and verify the webhooks
ConsentIQ sends you.

Go 1.22 or later. No dependencies beyond the standard library. Every network call takes a
`context.Context`.

```bash
go get github.com/iqworksai/consentiq-go
```

## Set up

```go
import (
	consentiq "github.com/iqworksai/consentiq-go"
	"github.com/iqworksai/consentiq-go/spec" // models, enums and protocol constants
)

client, err := consentiq.New(consentiq.Options{
	BaseURL:        "https://<your ConsentIQ host>",          // as the integration guide shows it
	APIKey:         os.Getenv("CONSENTIQ_KEY"),             // server API key from the property's Credentials
	IdentitySecret: os.Getenv("CONSENTIQ_IDENTITY_SECRET"), // optional, for Consents.Status
})
if err != nil {
	return err
}
```

Keep the API key and secrets on your server. Never send them to a browser or an app. The client and
its options print their secrets as `[redacted]`, and an API key with a line break is refused.

The `spec` package holds the API's models (such as `spec.ConsentPoint`), its enums (such as
`spec.ServerChannelAPI`) and protocol constants (such as `spec.SignatureHeader`).

## Record consent

```go
point, err := client.ConsentPoints.Get(ctx, "<consent point token>", nil)
// point.ConsentItems: []spec.ConsentPointItem{ConsentItemID, Label, Description, DataItems, IsRequired}

result, err := client.Consents.Record(ctx, consentiq.RecordConsentInput{
	Token:          "<consent point token>",
	Email:          "person@example.com",           // or Phone: "+919876543210"
	Items:          map[string]bool{"<consent_item_id>": true}, // every required item must be true
	Channel:        spec.ServerChannelAPI,          // optional: api, chatbot or ivr
	EvidenceRef:    "order-1234",                   // optional: what proves the person agreed
	IdempotencyKey: "order-1234",                   // recommended: your own ID for this one decision
})
// result.ConsentID, result.ProofHash
```

Each save carries an idempotency key, and a failed or timed-out request is retried with the same
key, so a retry returns the first record instead of creating a second one. Pass your own
`IdempotencyKey`, built from the order, call or message ID, so a repeat that starts on your side is
covered too, such as a redelivered message or a restarted process. A key is remembered for a day.

- It takes 8 to 128 letters, digits, `-` or `_`. Hash an ID that has other characters, such as a
  WhatsApp message ID: `sum := sha256.Sum256([]byte(messageID)); key := hex.EncodeToString(sum[:])`.
- Use a new key for each new decision. The same key with different input is refused with the code
  `idempotency_key_reused`.

If `Record` still fails after its retries, the error carries the key it used. Call it again with
that key and the same input:

```go
result, err := client.Consents.Record(ctx, input)
var apiErr *consentiq.Error
if errors.As(err, &apiErr) && apiErr.MayHaveSucceeded {
	input.IdempotencyKey = apiErr.IdempotencyKey
	saveForLater(input)
} else if err != nil {
	return err
}
```

## Check existing consent

```go
status, err := client.Consents.Status(ctx, consentiq.ConsentStatusInput{
	Token:      "<consent point token>",
	Identifier: "person@example.com",
})
// status.Skip, status.ConsentID
```

The client signs an identity token with `IdentitySecret`. To sign one yourself, for example to
hand it to a web page, call `consentiq.SignIdentityToken` with an `IdentityTokenInput` holding the
`Identifier`, `ConsentPointToken` and `Secret`.
Phone numbers must be in E.164 form with their country code. An identifier ConsentIQ would refuse,
such as an email without a dot in its domain or a phone number too short to be valid, returns an
error wrapping `consentiq.ErrInvalidArgument` instead of signing a token the server cannot match.

Pass `Redirect` with a URL on one of the consent page's redirect origins to get it back signed as
`RedirectURL` when `Skip` is true.

## Send events from your systems

Create an endpoint under **Settings > Inbound webhooks** in ConsentIQ and keep its URL and signing
secret.

```go
endpoint, err := client.InboundWebhook(os.Getenv("CONSENTIQ_INBOUND_URL"), os.Getenv("CONSENTIQ_INBOUND_SECRET"))

person := spec.InboundIdentifier{Type: spec.IdentifierTypeEmail, Value: "person@example.com"}
_, err = endpoint.AssertConsent(ctx, consentiq.InboundConsentInput{
	Identifier: person,
	Decisions:  map[string]bool{"<consent_item_id>": true},
	EventID:    "crm-event-123", // optional; a resend with the same ID is ignored
})
_, err = endpoint.WithdrawConsent(ctx, consentiq.InboundConsentInput{Identifier: person, Decisions: map[string]bool{"<consent_item_id>": false}})
_, err = endpoint.UpdateDsrStatus(ctx, consentiq.InboundDsrStatusInput{RequestID: "DSR-0042", Status: spec.InboundDsrStatusCompleted})
```

The endpoint shares the client's HTTP transport. `consentiq.NewInboundWebhook` creates one on its
own, without an API key.

## Verify ConsentIQ's webhooks

```go
http.HandleFunc("/hooks/consentiq", func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	event, err := consentiq.VerifyWebhook(body, r.Header, os.Getenv("CONSENTIQ_WEBHOOK_SECRET"), nil)
	if err != nil {
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}
	if event.IsConsentEvent() {
		consent, err := event.ConsentEvent()
		if err == nil && consent != nil {
			_ = consent.Data.Decisions.Purposes
		}
	}
	w.WriteHeader(http.StatusOK)
})
```

Pass the raw body, and cap its size as `http.MaxBytesReader` does above: the signature covers the
exact bytes. On success `VerifyWebhook` returns a `*consentiq.VerifiedWebhook` with the event's
`Type` and `ID`. Decode it with `ConsentEvent`, `DsrEvent` or `TestEvent`, each of which returns
`nil` for an event of another type, or with `Event` into the generic envelope for a type added
later. Otherwise it returns a `*consentiq.WebhookVerificationError` whose `Reason` is a
`spec.WebhookVerificationFailure` (missing, malformed, too old or wrong signature, or a body that is
not an event), and `consentiq.ErrEmptySecret` when the secret is empty. A signature header sent
more than once is read as its values joined, and any `v1` that matches verifies, so a webhook signed
with an old and a new secret during a rotation passes. `VerifyOptions` sets `Tolerance` and `Now`.
The event models keep fields they do not name in `AdditionalProperties`, and a status or type value
added later still decodes.

## Errors and retries

A refused request returns a `*consentiq.Error` with `Status`, `ErrorCode`, `Field` and, on a
`409`, `ConflictCode`.
Network failures, timeouts, `429` and `5xx` answers are retried up to three times with backoff,
honoring `Retry-After` as whole seconds or an HTTP date (any other value is ignored), capped by
`MaxDelay`. `MayHaveSucceeded` is true
when the request may have been recorded even though no answer arrived, and `IdempotencyKey` is the
key `Consents.Record` sent. A success answer that is not the expected JSON, lacks a required field
or holds null where the spec does not allow it (at any depth), or exceeds 10 MiB returns the error
code `INVALID_RESPONSE` without a retry. An oversized refusal is read by its status alone. Redirects are never
followed: a `3xx` is returned as an error, so the API key never goes to another host.

Tune it in `HTTPOptions` with `Retries` (`consentiq.Retries(0)` turns retries off), `BaseDelay`,
`MaxDelay` and `Timeout` (per attempt), or pass your own `HTTPClient`. The SDK sets
`CheckRedirect` on its own copy of that client, so it never follows a redirect; a custom
`Transport` must not follow redirects itself either. Canceling the context stops
the request and any retries, with the error code `CANCELED`.

## Development

```bash
git clone https://github.com/iqworksai/consentiq-sdk-tests
CONSENTIQ_SDK_VECTORS=$PWD/consentiq-sdk-tests/vectors/vectors.json go test -race ./...
```

The tests read the shared [conformance vectors](https://github.com/iqworksai/consentiq-sdk-tests),
which every ConsentIQ server SDK runs, from the path in `CONSENTIQ_SDK_VECTORS`, and fail when the
file is missing.

The `spec` package is generated from the ConsentIQ OpenAPI spec, API version 1.0.0, webhook contract
2026-09-10. Do not edit it by hand.

## License

[MIT](LICENSE)
