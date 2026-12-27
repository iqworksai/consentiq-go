// Code generated from the ConsentIQ OpenAPI spec. DO NOT EDIT.

package spec

const (
	APIVersion                     = "1.0.0"
	CollectServerMode              = "api"
	IdempotencyAlphabet            = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	IdempotencyHeader              = "Idempotency-Key"
	IdempotencyMaxLength           = 128
	IdempotencyMinLength           = 8
	IdempotencyKeyPatternEcma      = "^[A-Za-z0-9_-]{8,128}$"
	IdempotencyKeyRegex            = "\\A[\\-0-9A-Z_a-z]{8,128}\\z"
	IdempotencyReplayedHeader      = "Idempotent-Replayed"
	IdempotencyWindowSeconds       = 86400
	IdentityTokenAlgorithm         = "HMAC-SHA512"
	IdentityTokenDefaultTTLSeconds = 600
	IdentityTokenFormat            = "v2.<expiry unix seconds>.<hex HMAC-SHA512 of \"<identifier>:<consent point token>:<expiry>\">"
	IdentityTokenTTLSecondsMax     = 3600
	IdentityTokenTTLSecondsMin     = 1
	IdentityTokenVersion           = "v2"
	InboundMaxBodyBytes            = 131072
	SignatureAlgorithm             = "HMAC-SHA256"
	SignatureHeader                = "X-IQWorks-Signature"
	SignatureScheme                = "t=<unix seconds>,v1=<hex HMAC-SHA256 of \"<t>.<raw body>\">"
	SignatureToleranceSeconds      = 300
	WebhookContractVersion         = "2026-09-10"
	WebhookTestEventType           = "webhook.test"
)

var (
	ErrorReasons                = []string{"captcha_required"}
	IdempotencyConflictCodes    = []string{"idempotency_in_progress", "idempotency_key_reused"}
	WebhookEventTypes           = []string{"consent.created", "consent.updated", "consent.withdrawn", "dsr.created", "dsr.status_changed", "dsr.assigned", "dsr.overdue"}
	WebhookVerificationFailures = []string{"missing_signature", "malformed_signature", "timestamp_out_of_tolerance", "signature_mismatch", "invalid_payload"}
)
