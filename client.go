package consentiq

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/iqworksai/consentiq-go/spec"
)

var idempotencyKeyPattern = regexp.MustCompile(spec.IdempotencyKeyRegex)

// ValidIdempotencyKey reports whether key is a valid Idempotency-Key: 8 to 128 letters, digits,
// hyphens or underscores.
func ValidIdempotencyKey(key string) bool {
	return idempotencyKeyPattern.MatchString(key)
}

// Options configures a Client.
type Options struct {
	// BaseURL is the ConsentIQ host your properties live on, as the integration guide shows it,
	// starting with https://.
	BaseURL string
	// APIKey is a server API key (iqk_...) from the property's Credentials. Needed to record consent.
	APIKey string
	// IdentitySecret is the property's identity secret. Needed for Consents.Status unless you pass
	// an IdentityToken.
	IdentitySecret string
	HTTPOptions
}

// Client calls the ConsentIQ server API. It is safe for concurrent use.
type Client struct {
	// ConsentPoints reads consent pages.
	ConsentPoints *ConsentPointsService
	// Consents records and checks consent.
	Consents *ConsentsService

	baseURL        string
	apiKey         string
	identitySecret string
	transport      *transport
}

// ConsentPointsService reads consent pages. Reach it through Client.ConsentPoints.
type ConsentPointsService struct{ client *Client }

// ConsentsService records and checks consent. Reach it through Client.Consents.
type ConsentsService struct{ client *Client }

// New returns a Client. It returns an error wrapping ErrInvalidArgument when BaseURL is missing or
// is not an http or https URL.
func New(options Options) (*Client, error) {
	if !strings.HasPrefix(options.BaseURL, "https://") && !strings.HasPrefix(options.BaseURL, "http://") {
		return nil, invalidArgument("BaseURL is required: the ConsentIQ host from the integration guide, starting with https://")
	}
	if strings.ContainsAny(options.APIKey, "\r\n") {
		return nil, invalidArgument("APIKey must not contain a line break")
	}
	t, err := newTransport(options.HTTPOptions)
	if err != nil {
		return nil, err
	}
	c := &Client{
		baseURL:        strings.TrimRight(options.BaseURL, "/"),
		apiKey:         options.APIKey,
		identitySecret: options.IdentitySecret,
		transport:      t,
	}
	c.ConsentPoints = &ConsentPointsService{c}
	c.Consents = &ConsentsService{c}
	return c, nil
}

func (c *Client) url(op spec.Operation, pathParams map[string]string, query url.Values) (string, error) {
	path, err := op.BuildPath(pathParams)
	if err != nil {
		return "", invalidArgument("%s", err.Error())
	}
	u := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		u += "?" + encoded
	}
	return u, nil
}

// Get reads a consent page by its consent point token. options may be nil.
func (s *ConsentPointsService) Get(ctx context.Context, token string, options *GetConsentPointOptions) (*spec.ConsentPoint, error) {
	query := url.Values{}
	if options != nil && options.Lang != "" {
		query.Set("lang", options.Lang)
	}
	op := spec.OperationGetConsentPoint
	u, err := s.client.url(op, map[string]string{"token": token}, query)
	if err != nil {
		return nil, err
	}
	var point spec.ConsentPoint
	if _, err := s.client.transport.send(ctx, request{method: op.Method, url: u}, &point); err != nil {
		return nil, err
	}
	return &point, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// Record records one consent decision. Each save carries an idempotency key, the caller's or a
// generated one, and a failed or timed-out request is retried with the same key, so a retry returns
// the first record instead of creating a second one. When it still fails, the *Error carries the key
// it used and MayHaveSucceeded.
func (s *ConsentsService) Record(ctx context.Context, input RecordConsentInput) (*RecordConsentResult, error) {
	c := s.client
	if c.apiKey == "" {
		return nil, invalidArgument("APIKey is required to record consent: create a server API key under the property's Credentials")
	}
	if (input.Email == "") == (input.Phone == "") {
		return nil, invalidArgument("set exactly one of Email and Phone")
	}
	if input.Refusal == (input.Items != nil) {
		return nil, invalidArgument("set either Items or Refusal")
	}
	key := input.IdempotencyKey
	if key == "" {
		key = newUUID()
	}
	if !ValidIdempotencyKey(key) {
		return nil, invalidArgument("IdempotencyKey must be %d to %d letters, digits, hyphens or underscores", spec.IdempotencyMinLength, spec.IdempotencyMaxLength)
	}
	payload := spec.CollectRequest{
		Token:               input.Token,
		Mode:                spec.CollectServerMode,
		Email:               optional(input.Email),
		Phone:               optional(input.Phone),
		PhoneCountry:        optional(input.PhoneCountry),
		ConsentItemConsents: input.Items,
		EvidenceRef:         optional(input.EvidenceRef),
		Lang:                optional(input.Lang),
		IdentityToken:       optional(input.IdentityToken),
	}
	if input.Refusal {
		refusal := true
		payload.Refusal = &refusal
	}
	if input.Channel != "" {
		channel := input.Channel
		payload.Channel = &channel
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	op := spec.OperationRecordConsent
	u, err := c.url(op, nil, nil)
	if err != nil {
		return nil, err
	}
	authorization := "Bearer " + c.apiKey
	var answer spec.CollectResponse
	header, err := c.transport.send(ctx, request{
		method:         op.Method,
		url:            u,
		body:           body,
		headers:        func() (map[string]string, error) { return map[string]string{"Authorization": authorization}, nil },
		idempotencyKey: key,
	}, &answer)
	if err != nil {
		return nil, err
	}
	return &RecordConsentResult{
		ConsentID: answer.ConsentID,
		ProofHash: answer.ProofHash,
		Replayed:  header.Get(spec.IdempotencyReplayedHeader) == "true",
		Consent:   answer.Consent,
	}, nil
}

// Status checks whether a person already consented. Without an IdentityToken in input, the client
// signs one with its IdentitySecret.
func (s *ConsentsService) Status(ctx context.Context, input ConsentStatusInput) (*ConsentStatusResult, error) {
	c := s.client
	identityToken := input.IdentityToken
	if identityToken == "" {
		if c.identitySecret == "" {
			return nil, invalidArgument("IdentitySecret is required to check consent from a server, or pass IdentityToken")
		}
		var err error
		identityToken, err = SignIdentityToken(IdentityTokenInput{Identifier: input.Identifier, ConsentPointToken: input.Token, Secret: c.identitySecret})
		if err != nil {
			return nil, err
		}
	}
	identifier := input.Identifier
	body, err := json.Marshal(spec.ConsentStatusRequest{
		Token:         input.Token,
		Identifier:    &identifier,
		IdentityToken: &identityToken,
		Redirect:      optional(input.Redirect),
	})
	if err != nil {
		return nil, err
	}
	op := spec.OperationGetConsentStatus
	u, err := c.url(op, nil, nil)
	if err != nil {
		return nil, err
	}
	var answer spec.ConsentStatusResponse
	if _, err := c.transport.send(ctx, request{method: op.Method, url: u, body: body}, &answer); err != nil {
		return nil, err
	}
	result := &ConsentStatusResult{Skip: answer.Skip}
	if answer.ConsentID != nil {
		result.ConsentID = *answer.ConsentID
	}
	if answer.RedirectURL != nil {
		result.RedirectURL = *answer.RedirectURL
	}
	return result, nil
}

// InboundWebhook returns an inbound webhook endpoint that shares this client's HTTP transport,
// retries and timeout.
func (c *Client) InboundWebhook(endpointURL, secret string) (*InboundWebhook, error) {
	return newInboundWebhook(endpointURL, secret, c.transport)
}

const redacted = "[redacted]"

func redact(secret string) string {
	if secret == "" {
		return ""
	}
	return redacted
}

// String describes the options with the API key and identity secret redacted.
func (o Options) String() string {
	return fmt.Sprintf("consentiq.Options{BaseURL: %q, APIKey: %q, IdentitySecret: %q}", o.BaseURL, redact(o.APIKey), redact(o.IdentitySecret))
}

// GoString is String, so %#v never prints a secret either.
func (o Options) GoString() string { return o.String() }

// String describes the client with its secrets redacted.
func (c Client) String() string {
	return fmt.Sprintf("consentiq.Client{BaseURL: %q, APIKey: %q, IdentitySecret: %q}", c.baseURL, redact(c.apiKey), redact(c.identitySecret))
}

// GoString is String, so %#v never prints a secret either.
func (c Client) GoString() string { return c.String() }
