package consentiq

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/iqworksai/consentiq-go/spec"
)

// ErrInvalidArgument is wrapped by every error this SDK returns for an argument it refuses before
// sending anything, such as a malformed identifier or idempotency key. Test for it with errors.Is.
var ErrInvalidArgument = errors.New("consentiq: invalid argument")

// ErrEmptySecret is returned wherever a secret or key is empty. It wraps ErrInvalidArgument.
var ErrEmptySecret = fmt.Errorf("%w: secret is required: it is empty or missing, so check the environment variable it comes from", ErrInvalidArgument)

func invalidArgument(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidArgument}, args...)...)
}

// Error codes the SDK sets itself, beside the ones ConsentIQ sends (the ErrorCode constants).
const (
	// ErrorCodeTimeout: no answer arrived within the per-attempt timeout.
	ErrorCodeTimeout spec.ErrorCode = "TIMEOUT"
	// ErrorCodeNetworkError: the request could not be sent, or the connection dropped.
	ErrorCodeNetworkError spec.ErrorCode = "NETWORK_ERROR"
	// ErrorCodeInvalidResponse: a success answer that was not a JSON object of the expected shape.
	ErrorCodeInvalidResponse spec.ErrorCode = "INVALID_RESPONSE"
	// ErrorCodeHTTPError: a refusal without a ConsentIQ problem body, such as a proxy's error page.
	ErrorCodeHTTPError spec.ErrorCode = "HTTP_ERROR"
	// ErrorCodeCanceled: the caller's context was canceled or passed its deadline.
	ErrorCodeCanceled spec.ErrorCode = "CANCELED"
)

// Error is returned for a request ConsentIQ refused or that did not complete.
type Error struct {
	// Message is ConsentIQ's detail, or the SDK's own description.
	Message string
	// Status is the HTTP status, or 0 when no answer arrived.
	Status int
	// ErrorCode is the stable code to branch on: one ConsentIQ sent, or one of the SDK's own.
	ErrorCode spec.ErrorCode
	// ConflictCode is set on a 409 from an idempotent save: idempotency_in_progress or
	// idempotency_key_reused.
	ConflictCode spec.ConflictCode
	// Field names the request field at fault, when there is one.
	Field string
	// Body is the raw answer body, when there was one.
	Body []byte
	// MayHaveSucceeded is true when this request, or an earlier attempt at it, may have been
	// recorded before it failed.
	MayHaveSucceeded bool
	// IdempotencyKey is the key Consents.Record sent. Call it again with this key and the same input
	// to avoid a second record.
	IdempotencyKey string

	cause error
}

func (e *Error) Error() string {
	return "consentiq: " + e.Message
}

// Unwrap returns the underlying network or context error, if any.
func (e *Error) Unwrap() error {
	return e.cause
}

func errorFromResponse(status int, body []byte, mayHaveSucceeded bool, idempotencyKey string) *Error {
	// A type mismatch still fills the other fields, which is what a proxy's odd body needs.
	var problem spec.Problem
	_ = json.Unmarshal(body, &problem)
	e := &Error{
		Message:          problem.Detail,
		Status:           status,
		ErrorCode:        problem.ErrorCode,
		Body:             body,
		MayHaveSucceeded: mayHaveSucceeded,
		IdempotencyKey:   idempotencyKey,
	}
	if e.Message == "" {
		e.Message = problem.Error
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("ConsentIQ answered %d", status)
	}
	if e.ErrorCode == "" {
		e.ErrorCode = ErrorCodeHTTPError
	}
	if problem.Code != nil {
		e.ConflictCode = *problem.Code
	}
	if problem.Field != nil {
		e.Field = *problem.Field
	}
	return e
}

// WebhookVerificationError is returned by VerifyWebhook when a webhook does not verify.
// Reason is one of the WebhookVerificationFailure constants.
type WebhookVerificationError struct {
	Reason  spec.WebhookVerificationFailure
	Message string
}

func (e *WebhookVerificationError) Error() string {
	return "consentiq: webhook not verified (" + string(e.Reason) + "): " + e.Message
}
