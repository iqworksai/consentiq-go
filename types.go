package consentiq

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/iqworksai/consentiq-go/spec"
)

// GetConsentPointOptions tunes ConsentPoints.Get.
type GetConsentPointOptions struct {
	// Lang is the language code to read the consent page in. Empty means the page's default.
	Lang string
}

// RecordConsentInput is one consent decision for Consents.Record. Set exactly one of Email and
// Phone, and either Items or Refusal.
type RecordConsentInput struct {
	// Token is the consent point token of the consent page.
	Token string
	// Email identifies the person on a consent page that identifies people by email.
	Email string
	// Phone identifies the person on a consent page that identifies people by phone, in E.164 form.
	Phone string
	// PhoneCountry is a two-letter country code for a phone number sent without its country code.
	PhoneCountry string
	// Items maps each consent item ID to granted (true) or declined (false). Every required item
	// must be true.
	Items map[string]bool
	// Refusal records an all-declined decision instead of Items.
	Refusal bool
	// Channel is where the person agreed, shown on the record.
	Channel spec.ServerChannel
	// EvidenceRef is a call ID, recording reference or conversation ID that proves the person agreed.
	EvidenceRef string
	// Lang is the language code the notice was shown in.
	Lang string
	// IdentityToken is a v2 identity token, which records the consent as verified by your organization.
	IdentityToken string
	// IdempotencyKey makes the save safe to repeat: the same key with the same request returns the
	// first record for a day. One is generated per call when empty; pass your own, built from your
	// order, call or message ID, to keep that safety across restarts.
	IdempotencyKey string
}

// RecordConsentResult is what Consents.Record returns.
type RecordConsentResult struct {
	ConsentID string
	ProofHash string
	// Replayed is true when ConsentIQ answered from an earlier save with the same idempotency key.
	Replayed bool
	// Consent is what was recorded. It is nil in an answer replayed for an idempotency key.
	Consent *spec.CapturedConsent
}

// ConsentStatusInput asks Consents.Status whether a person already consented.
type ConsentStatusInput struct {
	// Token is the consent point token of the consent page.
	Token string
	// Identifier is the person's email or phone number (E.164).
	Identifier string
	// IdentityToken is sent as is. When empty, the client signs one with its IdentitySecret.
	IdentityToken string
	// Redirect is a URL to have signed and returned as RedirectURL when the person may skip. Its
	// origin must be one of the consent page's redirects. Without it, no RedirectURL comes back.
	Redirect string
}

// ConsentStatusResult is what Consents.Status returns.
type ConsentStatusResult struct {
	// Skip is true when the person already holds a current consent with every required item granted.
	Skip bool
	// ConsentID is set only when Skip is true and the identity token verified.
	ConsentID string
	// RedirectURL is set only when Skip is true, the identity token verified and Redirect was given.
	RedirectURL string
}

// InboundConsentInput is a consent decision made in one of your own systems.
type InboundConsentInput struct {
	Identifier spec.InboundIdentifier
	// Decisions maps each consent item ID to true (granted) or false (withdrawn), 1 to 200 items.
	Decisions map[string]bool
	// EventID is your own ID for this event; a resend with the same ID is ignored. Generated when empty.
	EventID string
	// OccurredAt is when it happened in your system. Zero means now.
	OccurredAt time.Time
}

// InboundDsrStatusInput closes a rights request your own team fulfilled or rejected.
type InboundDsrStatusInput struct {
	// RequestID is the ID ConsentIQ shows for the request, such as DSR-0042.
	RequestID string
	Status    spec.InboundDsrStatus
	// EventID is your own ID for this event; a resend with the same ID is ignored. Generated when empty.
	EventID string
	// OccurredAt is when it happened in your system. Zero means now.
	OccurredAt time.Time
}

// InboundResult is what ConsentIQ answered to an inbound event.
type InboundResult struct {
	// EventID is the event ID sent, yours or the generated one.
	EventID string
	// ID is ConsentIQ's own ID for the event.
	ID        string
	Status    spec.InboundStatus
	Duplicate bool
}

// VerifiedWebhook is a webhook that VerifyWebhook accepted. Decode it with the accessor for its
// type: ConsentEvent, DsrEvent or TestEvent, each of which returns nil for an event of another type,
// or Event, the generic envelope, for a type added after this SDK was built.
type VerifiedWebhook struct {
	// Type is the event type, such as consent.created.
	Type string
	// ID is the event id, the same on every retry, so a receiver can drop duplicates.
	ID string
	// Raw is the whole verified body.
	Raw json.RawMessage
}

// IsConsentEvent reports whether the event is one of the consent.* events.
func (e *VerifiedWebhook) IsConsentEvent() bool { return strings.HasPrefix(e.Type, "consent.") }

// IsDsrEvent reports whether the event is one of the dsr.* events.
func (e *VerifiedWebhook) IsDsrEvent() bool { return strings.HasPrefix(e.Type, "dsr.") }

// IsTestEvent reports whether the event is the webhook.test event.
func (e *VerifiedWebhook) IsTestEvent() bool { return e.Type == spec.WebhookTestEventType }

func decodeEvent[T any](matches bool, raw json.RawMessage) (*T, error) {
	if !matches {
		return nil, nil
	}
	var event T
	if err := json.Unmarshal(raw, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

// ConsentEvent decodes a consent.* event, or returns nil, nil for another type.
func (e *VerifiedWebhook) ConsentEvent() (*spec.ConsentWebhookEvent, error) {
	return decodeEvent[spec.ConsentWebhookEvent](e.IsConsentEvent(), e.Raw)
}

// DsrEvent decodes a dsr.* event, or returns nil, nil for another type.
func (e *VerifiedWebhook) DsrEvent() (*spec.DsrWebhookEvent, error) {
	return decodeEvent[spec.DsrWebhookEvent](e.IsDsrEvent(), e.Raw)
}

// TestEvent decodes the webhook.test event, or returns nil, nil for another type.
func (e *VerifiedWebhook) TestEvent() (*spec.WebhookTestEvent, error) {
	return decodeEvent[spec.WebhookTestEvent](e.IsTestEvent(), e.Raw)
}

// Event decodes any event into the generic envelope.
func (e *VerifiedWebhook) Event() (*spec.WebhookEvent, error) {
	return decodeEvent[spec.WebhookEvent](true, e.Raw)
}
