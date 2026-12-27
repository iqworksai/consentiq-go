// Code generated from the ConsentIQ OpenAPI spec. DO NOT EDIT.

package spec

import (
	"fmt"
	"net/url"
	"strings"
)

// Operation describes one endpoint of the ConsentIQ server API.
type Operation struct {
	OperationID string
	Method      string
	// Path has {name} placeholders for its path parameters.
	Path        string
	PathParams  []string
	QueryParams []string
	// Idempotent is true when the operation takes an Idempotency-Key header.
	Idempotent bool
	// Auth is "bearer" for a property API key, "signature" for a body signed with the endpoint's secret, or empty.
	Auth            string
	RequestBody     string
	Response        string
	SuccessStatuses []int
	ErrorCodes      []ErrorCode
}

// OperationGetConsentPoint: Read a consent page
var OperationGetConsentPoint = Operation{
	OperationID:     "getConsentPoint",
	Method:          "GET",
	Path:            "/api/public/consent-point/{token}",
	PathParams:      []string{"token"},
	QueryParams:     []string{"lang", "ui"},
	Idempotent:      false,
	Auth:            "",
	RequestBody:     "",
	Response:        "ConsentPoint",
	SuccessStatuses: []int{200},
	ErrorCodes:      []ErrorCode{ErrorCodeNotFound, ErrorCodeRateLimited, ErrorCodeServiceUnavailable},
}

// OperationGetConsentStatus: Check whether a person already consented
var OperationGetConsentStatus = Operation{
	OperationID:     "getConsentStatus",
	Method:          "POST",
	Path:            "/api/public/consent-status",
	PathParams:      []string{},
	QueryParams:     []string{},
	Idempotent:      false,
	Auth:            "",
	RequestBody:     "ConsentStatusRequest",
	Response:        "ConsentStatusResponse",
	SuccessStatuses: []int{200},
	ErrorCodes:      []ErrorCode{ErrorCodeCaptchaRequired, ErrorCodeInternalError, ErrorCodeMissingRequiredField, ErrorCodeNotFound, ErrorCodeOriginNotAllowed, ErrorCodeRateLimited, ErrorCodeServiceUnavailable},
}

// OperationRecordConsent: Record a consent decision
var OperationRecordConsent = Operation{
	OperationID:     "recordConsent",
	Method:          "POST",
	Path:            "/api/public/collect",
	PathParams:      []string{},
	QueryParams:     []string{},
	Idempotent:      true,
	Auth:            "bearer",
	RequestBody:     "CollectRequest",
	Response:        "CollectResponse",
	SuccessStatuses: []int{200},
	ErrorCodes:      []ErrorCode{ErrorCodeCaptchaFailed, ErrorCodeCaptchaRequired, ErrorCodeConflict, ErrorCodeForbidden, ErrorCodeIdentityNotVerified, ErrorCodeInternalError, ErrorCodeInvalidInput, ErrorCodeMissingRequiredField, ErrorCodeNotFound, ErrorCodeOriginNotAllowed, ErrorCodeRateLimited, ErrorCodeServiceUnavailable, ErrorCodeUnauthorized, ErrorCodeValidationError},
}

// OperationSendInboundEvent: Send an event from your own systems
var OperationSendInboundEvent = Operation{
	OperationID:     "sendInboundEvent",
	Method:          "POST",
	Path:            "/api/public/webhooks/in/{endpointId}",
	PathParams:      []string{"endpointId"},
	QueryParams:     []string{},
	Idempotent:      false,
	Auth:            "signature",
	RequestBody:     "InboundEvent",
	Response:        "InboundResponse",
	SuccessStatuses: []int{200, 202},
	ErrorCodes:      []ErrorCode{ErrorCodeConflict, ErrorCodeInternalError, ErrorCodeInvalidInput, ErrorCodeMissingRequiredField, ErrorCodeNotFound, ErrorCodePayloadTooLarge, ErrorCodeRateLimited, ErrorCodeServiceUnavailable, ErrorCodeUnauthorized, ErrorCodeValidationError},
}

// BuildPath returns the path with each parameter percent-encoded as one path segment, or an error when one is missing, empty, blank, "." or "..".
func (o Operation) BuildPath(params map[string]string) (string, error) {
	path := o.Path
	for _, name := range o.PathParams {
		value, ok := params[name]
		if !ok || strings.TrimSpace(value) == "" || value == "." || value == ".." {
			return "", fmt.Errorf("%s needs the path parameter %s", o.OperationID, name)
		}
		path = strings.ReplaceAll(path, "{"+name+"}", url.PathEscape(value))
	}
	return path, nil
}

// Operations lists every operation, by operationId.
var Operations = []Operation{
	OperationGetConsentPoint,
	OperationGetConsentStatus,
	OperationRecordConsent,
	OperationSendInboundEvent,
}
