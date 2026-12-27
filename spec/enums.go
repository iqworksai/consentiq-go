// Code generated from the ConsentIQ OpenAPI spec. DO NOT EDIT.

package spec

// ConflictCode: Sent as code on a 409 from collect with an Idempotency-Key. idempotency_in_progress: try again shortly. idempotency_key_reused: the key was used for a different request.
type ConflictCode string

const (
	ConflictCodeIdempotencyInProgress ConflictCode = "idempotency_in_progress"
	ConflictCodeIdempotencyKeyReused  ConflictCode = "idempotency_key_reused"
)

// ConflictCodeValues lists every ConflictCode the spec defines.
var ConflictCodeValues = []ConflictCode{ConflictCodeIdempotencyInProgress, ConflictCodeIdempotencyKeyReused}

type ConsentVariant string

const (
	ConsentVariantAdult ConsentVariant = "adult"
	ConsentVariantChild ConsentVariant = "child"
)

// ConsentVariantValues lists every ConsentVariant the spec defines.
var ConsentVariantValues = []ConsentVariant{ConsentVariantAdult, ConsentVariantChild}

type DecisionStatus string

const (
	DecisionStatusDenied  DecisionStatus = "denied"
	DecisionStatusGranted DecisionStatus = "granted"
)

// DecisionStatusValues lists every DecisionStatus the spec defines.
var DecisionStatusValues = []DecisionStatus{DecisionStatusDenied, DecisionStatusGranted}

// ErrorCode: Every errorCode the endpoints here send. Each operation lists its own under x-error-codes.
type ErrorCode string

const (
	ErrorCodeCaptchaFailed        ErrorCode = "CAPTCHA_FAILED"
	ErrorCodeCaptchaRequired      ErrorCode = "CAPTCHA_REQUIRED"
	ErrorCodeConflict             ErrorCode = "CONFLICT"
	ErrorCodeForbidden            ErrorCode = "FORBIDDEN"
	ErrorCodeIdentityNotVerified  ErrorCode = "IDENTITY_NOT_VERIFIED"
	ErrorCodeInternalError        ErrorCode = "INTERNAL_ERROR"
	ErrorCodeInvalidInput         ErrorCode = "INVALID_INPUT"
	ErrorCodeMissingRequiredField ErrorCode = "MISSING_REQUIRED_FIELD"
	ErrorCodeNotFound             ErrorCode = "NOT_FOUND"
	ErrorCodeOriginNotAllowed     ErrorCode = "ORIGIN_NOT_ALLOWED"
	ErrorCodePayloadTooLarge      ErrorCode = "PAYLOAD_TOO_LARGE"
	ErrorCodeRateLimited          ErrorCode = "RATE_LIMITED"
	ErrorCodeServiceUnavailable   ErrorCode = "SERVICE_UNAVAILABLE"
	ErrorCodeUnauthorized         ErrorCode = "UNAUTHORIZED"
	ErrorCodeValidationError      ErrorCode = "VALIDATION_ERROR"
)

// ErrorCodeValues lists every ErrorCode the spec defines.
var ErrorCodeValues = []ErrorCode{ErrorCodeCaptchaFailed, ErrorCodeCaptchaRequired, ErrorCodeConflict, ErrorCodeForbidden, ErrorCodeIdentityNotVerified, ErrorCodeInternalError, ErrorCodeInvalidInput, ErrorCodeMissingRequiredField, ErrorCodeNotFound, ErrorCodeOriginNotAllowed, ErrorCodePayloadTooLarge, ErrorCodeRateLimited, ErrorCodeServiceUnavailable, ErrorCodeUnauthorized, ErrorCodeValidationError}

// ErrorReason: A machine-readable error value some answers carry in place of prose. captcha_required: show a captcha and send the same request again with captchaToken.
type ErrorReason string

const (
	ErrorReasonCaptchaRequired ErrorReason = "captcha_required"
)

// ErrorReasonValues lists every ErrorReason the spec defines.
var ErrorReasonValues = []ErrorReason{ErrorReasonCaptchaRequired}

type IdentifierType string

const (
	IdentifierTypeEmail IdentifierType = "email"
	IdentifierTypePhone IdentifierType = "phone"
)

// IdentifierTypeValues lists every IdentifierType the spec defines.
var IdentifierTypeValues = []IdentifierType{IdentifierTypeEmail, IdentifierTypePhone}

type InboundDsrStatus string

const (
	InboundDsrStatusCompleted InboundDsrStatus = "Completed"
	InboundDsrStatusRejected  InboundDsrStatus = "Rejected"
)

// InboundDsrStatusValues lists every InboundDsrStatus the spec defines.
var InboundDsrStatusValues = []InboundDsrStatus{InboundDsrStatusCompleted, InboundDsrStatusRejected}

type InboundEventType string

const (
	InboundEventTypeConsentAsserted  InboundEventType = "consent.asserted"
	InboundEventTypeConsentWithdrawn InboundEventType = "consent.withdrawn"
	InboundEventTypeDsrStatusUpdate  InboundEventType = "dsr.status_update"
)

// InboundEventTypeValues lists every InboundEventType the spec defines.
var InboundEventTypeValues = []InboundEventType{InboundEventTypeConsentAsserted, InboundEventTypeConsentWithdrawn, InboundEventTypeDsrStatusUpdate}

type InboundStatus string

const (
	InboundStatusAccepted InboundStatus = "accepted"
	InboundStatusApplied  InboundStatus = "applied"
	InboundStatusIgnored  InboundStatus = "ignored"
)

// InboundStatusValues lists every InboundStatus the spec defines.
var InboundStatusValues = []InboundStatus{InboundStatusAccepted, InboundStatusApplied, InboundStatusIgnored}

type ServerChannel string

const (
	ServerChannelAPI     ServerChannel = "api"
	ServerChannelChatbot ServerChannel = "chatbot"
	ServerChannelIvr     ServerChannel = "ivr"
)

// ServerChannelValues lists every ServerChannel the spec defines.
var ServerChannelValues = []ServerChannel{ServerChannelAPI, ServerChannelChatbot, ServerChannelIvr}

type TextDirection string

const (
	TextDirectionLtr TextDirection = "ltr"
	TextDirectionRTL TextDirection = "rtl"
)

// TextDirectionValues lists every TextDirection the spec defines.
var TextDirectionValues = []TextDirection{TextDirectionLtr, TextDirectionRTL}

// WebhookDecisionStatus: The state of one purpose, category or channel decision: granted, denied, or withdrawn after it was granted.
type WebhookDecisionStatus string

const (
	WebhookDecisionStatusDenied    WebhookDecisionStatus = "denied"
	WebhookDecisionStatusGranted   WebhookDecisionStatus = "granted"
	WebhookDecisionStatusWithdrawn WebhookDecisionStatus = "withdrawn"
)

// WebhookDecisionStatusValues lists every WebhookDecisionStatus the spec defines.
var WebhookDecisionStatusValues = []WebhookDecisionStatus{WebhookDecisionStatusDenied, WebhookDecisionStatusGranted, WebhookDecisionStatusWithdrawn}

// WebhookVerificationFailure: Why a receiver refuses a webhook. The SDK test vectors use these as their expected outcomes.
type WebhookVerificationFailure string

const (
	WebhookVerificationFailureInvalidPayload          WebhookVerificationFailure = "invalid_payload"
	WebhookVerificationFailureMalformedSignature      WebhookVerificationFailure = "malformed_signature"
	WebhookVerificationFailureMissingSignature        WebhookVerificationFailure = "missing_signature"
	WebhookVerificationFailureSignatureMismatch       WebhookVerificationFailure = "signature_mismatch"
	WebhookVerificationFailureTimestampOutOfTolerance WebhookVerificationFailure = "timestamp_out_of_tolerance"
)

// WebhookVerificationFailureValues lists every WebhookVerificationFailure the spec defines.
var WebhookVerificationFailureValues = []WebhookVerificationFailure{WebhookVerificationFailureInvalidPayload, WebhookVerificationFailureMalformedSignature, WebhookVerificationFailureMissingSignature, WebhookVerificationFailureSignatureMismatch, WebhookVerificationFailureTimestampOutOfTolerance}
