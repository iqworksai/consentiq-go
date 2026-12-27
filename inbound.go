package consentiq

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/iqworksai/consentiq-go/spec"
)

// InboundWebhookOptions configures an InboundWebhook.
type InboundWebhookOptions struct {
	// URL is the endpoint URL from Settings > Inbound webhooks in ConsentIQ.
	URL string
	// Secret is the endpoint's signing secret, shown once when it was created.
	Secret string
	HTTPOptions
}

// InboundWebhook sends events to a ConsentIQ inbound webhook endpoint. Each request is signed afresh
// on every attempt, and a resend keeps the same event_id, so ConsentIQ applies an event once however
// many times it arrives. It needs no API key, and is safe for concurrent use.
type InboundWebhook struct {
	transport *transport
	url       string
	secret    string
}

// NewInboundWebhook returns an InboundWebhook. It returns ErrEmptySecret when the secret is empty,
// and an error wrapping ErrInvalidArgument when the URL is not an http or https URL.
func NewInboundWebhook(options InboundWebhookOptions) (*InboundWebhook, error) {
	t, err := newTransport(options.HTTPOptions)
	if err != nil {
		return nil, err
	}
	return newInboundWebhook(options.URL, options.Secret, t)
}

func newInboundWebhook(endpointURL, secret string, t *transport) (*InboundWebhook, error) {
	if !strings.HasPrefix(endpointURL, "https://") && !strings.HasPrefix(endpointURL, "http://") {
		return nil, invalidArgument("URL must be the endpoint URL from ConsentIQ, starting with https://")
	}
	if secret == "" {
		return nil, ErrEmptySecret
	}
	return &InboundWebhook{transport: t, url: endpointURL, secret: secret}, nil
}

// String describes the options with the signing secret redacted.
func (o InboundWebhookOptions) String() string {
	return fmt.Sprintf("consentiq.InboundWebhookOptions{URL: %q, Secret: %q}", o.URL, redact(o.Secret))
}

// GoString is String, so %#v never prints the secret either.
func (o InboundWebhookOptions) GoString() string { return o.String() }

// String describes the endpoint with its signing secret redacted.
func (w InboundWebhook) String() string {
	return fmt.Sprintf("consentiq.InboundWebhook{URL: %q, Secret: %q}", w.url, redact(w.secret))
}

// GoString is String, so %#v never prints the secret either.
func (w InboundWebhook) GoString() string { return w.String() }

func isoTime(t time.Time) string {
	if t.IsZero() {
		t = time.Now()
	}
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func (w *InboundWebhook) send(ctx context.Context, event spec.InboundEvent) (*InboundResult, error) {
	if event.EventID == "" {
		event.EventID = newUUID()
	}
	body, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	var answer spec.InboundResponse
	if _, err := w.transport.send(ctx, request{
		method: spec.OperationSendInboundEvent.Method,
		url:    w.url,
		body:   body,
		headers: func() (map[string]string, error) {
			signature, err := SignWebhookPayload(body, w.secret, time.Time{})
			return map[string]string{spec.SignatureHeader: signature}, err
		},
	}, &answer); err != nil {
		return nil, err
	}
	result := &InboundResult{EventID: event.EventID, ID: answer.EventID, Status: answer.Status}
	if answer.Duplicate != nil {
		result.Duplicate = *answer.Duplicate
	}
	return result, nil
}

func (w *InboundWebhook) consent(ctx context.Context, eventType spec.InboundEventType, input InboundConsentInput) (*InboundResult, error) {
	identifier := input.Identifier
	occurredAt := isoTime(input.OccurredAt)
	return w.send(ctx, spec.InboundEvent{
		EventID:    input.EventID,
		Type:       eventType,
		OccurredAt: &occurredAt,
		Identifier: &identifier,
		Decisions:  input.Decisions,
	})
}

// AssertConsent records consent the person gave in one of your own systems.
func (w *InboundWebhook) AssertConsent(ctx context.Context, input InboundConsentInput) (*InboundResult, error) {
	return w.consent(ctx, spec.InboundEventTypeConsentAsserted, input)
}

// WithdrawConsent records a withdrawal the person made in one of your own systems.
func (w *InboundWebhook) WithdrawConsent(ctx context.Context, input InboundConsentInput) (*InboundResult, error) {
	return w.consent(ctx, spec.InboundEventTypeConsentWithdrawn, input)
}

// UpdateDsrStatus closes a rights request that your own team fulfilled or rejected.
func (w *InboundWebhook) UpdateDsrStatus(ctx context.Context, input InboundDsrStatusInput) (*InboundResult, error) {
	requestID := input.RequestID
	status := input.Status
	occurredAt := isoTime(input.OccurredAt)
	return w.send(ctx, spec.InboundEvent{
		EventID:    input.EventID,
		Type:       spec.InboundEventTypeDsrStatusUpdate,
		OccurredAt: &occurredAt,
		RequestID:  &requestID,
		Status:     &status,
	})
}
