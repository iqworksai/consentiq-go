// Code generated from the ConsentIQ OpenAPI spec. DO NOT EDIT.

package spec

import "encoding/json"

// CapturedConsent: What was recorded. Sent with a new save; an answer replayed for an Idempotency-Key leaves it out.
type CapturedConsent struct {
	ConsentMethod     string                       `json:"consentMethod"`
	ConsentPageID     string                       `json:"consentPageId"`
	ConsentedAt       string                       `json:"consentedAt"`
	Decisions         CapturedConsentDecisions     `json:"decisions"`
	GeoCountry        *string                      `json:"geoCountry"`
	PrivacyNotice     CapturedConsentPrivacyNotice `json:"privacyNotice"`
	PropertyKey       string                       `json:"propertyKey"`
	RegulationApplied string                       `json:"regulationApplied"`
}

// CapturedConsentRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var CapturedConsentRequiredFields = []string{"consentMethod", "consentPageId", "consentedAt", "decisions", "geoCountry", "privacyNotice", "propertyKey", "regulationApplied"}

// RequiredFields returns a copy of CapturedConsentRequiredFields, so an SDK can ask any model for its required keys.
func (CapturedConsent) RequiredFields() []string {
	return append([]string(nil), CapturedConsentRequiredFields...)
}

// CapturedConsentNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var CapturedConsentNonNullFields = []string{"consentMethod", "consentPageId", "consentedAt", "decisions", "privacyNotice", "propertyKey", "regulationApplied"}

// NonNullFields returns a copy of CapturedConsentNonNullFields.
func (CapturedConsent) NonNullFields() []string {
	return append([]string(nil), CapturedConsentNonNullFields...)
}

type CapturedConsentDecisions struct {
	Purposes []CapturedPurposeDecision `json:"purposes"`
}

// CapturedConsentDecisionsRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var CapturedConsentDecisionsRequiredFields = []string{"purposes"}

// RequiredFields returns a copy of CapturedConsentDecisionsRequiredFields, so an SDK can ask any model for its required keys.
func (CapturedConsentDecisions) RequiredFields() []string {
	return append([]string(nil), CapturedConsentDecisionsRequiredFields...)
}

// CapturedConsentDecisionsNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var CapturedConsentDecisionsNonNullFields = []string{"purposes"}

// NonNullFields returns a copy of CapturedConsentDecisionsNonNullFields.
func (CapturedConsentDecisions) NonNullFields() []string {
	return append([]string(nil), CapturedConsentDecisionsNonNullFields...)
}

type CapturedConsentPrivacyNotice struct {
	ID      string `json:"id"`
	Version *int64 `json:"version"`
}

// CapturedConsentPrivacyNoticeRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var CapturedConsentPrivacyNoticeRequiredFields = []string{"id", "version"}

// RequiredFields returns a copy of CapturedConsentPrivacyNoticeRequiredFields, so an SDK can ask any model for its required keys.
func (CapturedConsentPrivacyNotice) RequiredFields() []string {
	return append([]string(nil), CapturedConsentPrivacyNoticeRequiredFields...)
}

// CapturedConsentPrivacyNoticeNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var CapturedConsentPrivacyNoticeNonNullFields = []string{"id"}

// NonNullFields returns a copy of CapturedConsentPrivacyNoticeNonNullFields.
func (CapturedConsentPrivacyNotice) NonNullFields() []string {
	return append([]string(nil), CapturedConsentPrivacyNoticeNonNullFields...)
}

type CapturedPurposeDecision struct {
	ConsentItemID string         `json:"consentItemId"`
	IsRequired    bool           `json:"isRequired"`
	Label         *string        `json:"label"`
	Status        DecisionStatus `json:"status"`
}

// CapturedPurposeDecisionRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var CapturedPurposeDecisionRequiredFields = []string{"consentItemId", "isRequired", "label", "status"}

// RequiredFields returns a copy of CapturedPurposeDecisionRequiredFields, so an SDK can ask any model for its required keys.
func (CapturedPurposeDecision) RequiredFields() []string {
	return append([]string(nil), CapturedPurposeDecisionRequiredFields...)
}

// CapturedPurposeDecisionNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var CapturedPurposeDecisionNonNullFields = []string{"consentItemId", "isRequired", "status"}

// NonNullFields returns a copy of CapturedPurposeDecisionNonNullFields.
func (CapturedPurposeDecision) NonNullFields() []string {
	return append([]string(nil), CapturedPurposeDecisionNonNullFields...)
}

type CollectRequest struct {
	// Where the person agreed. Shown on the record. Requires an API key.
	Channel *ServerChannel `json:"channel,omitempty"`
	// Consent item ID to granted (true) or declined (false). Required unless refusal is true.
	ConsentItemConsents map[string]bool `json:"consentItemConsents,omitempty"`
	// Required when the consent page identifies people by email.
	Email *string `json:"email,omitempty"`
	// Call ID, recording reference or conversation ID that proves the person agreed. Requires an API key.
	EvidenceRef *string `json:"evidenceRef,omitempty"`
	// A v2 identity token for this person and consent page, signed with the property's identity secret: v2.<expiry unix seconds>.<hex HMAC-SHA512 of "<identifier>:<consent point token>:<expiry>">, expiring 1 to 3600 seconds from now. The record then shows the identity as verified by your organization. Required when the property requires a verified identity; a token that does not verify is refused, never ignored.
	IdentityToken *string `json:"identityToken,omitempty"`
	// Language code the notice was presented in.
	Lang *string `json:"lang,omitempty"`
	// Server calls use api.
	Mode string `json:"mode"`
	// Caller number in E.164 form, for example +919876543210. Send phone or email, whichever the consent page identifies people by.
	Phone *string `json:"phone,omitempty"`
	// Two-letter country code, for example IN, for a phone number sent without its country code. Without it, your organization's country is used.
	PhoneCountry *string `json:"phoneCountry,omitempty"`
	// Record an all-declined decision.
	Refusal *bool `json:"refusal,omitempty"`
	// The consent point token of the consent page.
	Token string `json:"token"`
}

// CollectRequestRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var CollectRequestRequiredFields = []string{"mode", "token"}

// RequiredFields returns a copy of CollectRequestRequiredFields, so an SDK can ask any model for its required keys.
func (CollectRequest) RequiredFields() []string {
	return append([]string(nil), CollectRequestRequiredFields...)
}

// CollectRequestNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var CollectRequestNonNullFields = []string{"mode", "token"}

// NonNullFields returns a copy of CollectRequestNonNullFields.
func (CollectRequest) NonNullFields() []string {
	return append([]string(nil), CollectRequestNonNullFields...)
}

type CollectResponse struct {
	Consent   *CapturedConsent `json:"consent,omitempty"`
	ConsentID string           `json:"consentId"`
	ProofHash string           `json:"proofHash"`
	// Sent only for the hosted redirect and popup modes, so never in answer to mode api.
	RedirectURL *string `json:"redirectUrl,omitempty"`
	Success     bool    `json:"success"`
}

// CollectResponseRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var CollectResponseRequiredFields = []string{"consentId", "proofHash", "success"}

// RequiredFields returns a copy of CollectResponseRequiredFields, so an SDK can ask any model for its required keys.
func (CollectResponse) RequiredFields() []string {
	return append([]string(nil), CollectResponseRequiredFields...)
}

// CollectResponseNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var CollectResponseNonNullFields = []string{"consentId", "proofHash", "success"}

// NonNullFields returns a copy of CollectResponseNonNullFields.
func (CollectResponse) NonNullFields() []string {
	return append([]string(nil), CollectResponseNonNullFields...)
}

// ConsentCreatedEvent: The consent.created webhook.
type ConsentCreatedEvent struct {
	Data     ConsentWebhookData   `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentCreatedEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentCreatedEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of ConsentCreatedEventRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentCreatedEvent) RequiredFields() []string {
	return append([]string(nil), ConsentCreatedEventRequiredFields...)
}

// ConsentCreatedEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentCreatedEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of ConsentCreatedEventNonNullFields.
func (ConsentCreatedEvent) NonNullFields() []string {
	return append([]string(nil), ConsentCreatedEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentCreatedEvent) UnmarshalJSON(data []byte) error {
	type plain ConsentCreatedEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentCreatedEvent) MarshalJSON() ([]byte, error) {
	type plain ConsentCreatedEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// ConsentPoint: Fields not named here are also sent; a client must ignore what it does not know.
type ConsentPoint struct {
	Branding                ConsentPointBranding `json:"branding"`
	ChildrenStatementByLang map[string]string    `json:"childrenStatementByLang,omitempty"`
	// The same as content.consentItems.
	ConsentItems   []ConsentPointItem  `json:"consentItems"`
	ConsentVariant ConsentVariant      `json:"consentVariant"`
	Content        ConsentPointContent `json:"content"`
	// The caller's country, when it could be worked out.
	DefaultCountry             *string           `json:"defaultCountry,omitempty"`
	DefaultLanguage            string            `json:"defaultLanguage"`
	Dir                        TextDirection     `json:"dir"`
	DisabledStatementByLang    map[string]string `json:"disabledStatementByLang,omitempty"`
	FiduciaryLabel             *string           `json:"fiduciaryLabel,omitempty"`
	GuardianVerificationStrict *bool             `json:"guardianVerificationStrict,omitempty"`
	// Which identifier collect needs for this page.
	IdentifierType              IdentifierType `json:"identifierType"`
	IdentityVerificationEnabled *bool          `json:"identityVerificationEnabled,omitempty"`
	IsRTL                       bool           `json:"isRtl"`
	Kiosk                       *bool          `json:"kiosk,omitempty"`
	// The language this answer is in.
	Lang                string                 `json:"lang"`
	Languages           []ConsentPointLanguage `json:"languages"`
	MinKioskVersion     *string                `json:"minKioskVersion,omitempty"`
	Mode                string                 `json:"mode"`
	NoticeByLang        map[string]string      `json:"noticeByLang,omitempty"`
	NoticeURL           *string                `json:"noticeUrl,omitempty"`
	PreferenceCenterURL *string                `json:"preferenceCenterUrl,omitempty"`
	// Older name for consentItems, with purpose_id for consent_item_id. Use consentItems.
	//
	// Deprecated: kept for older clients.
	Purposes  []map[string]any `json:"purposes,omitempty"`
	ReadAloud *bool            `json:"readAloud,omitempty"`
	// Whether collect accepts refusal: true.
	RecordRefusals  bool    `json:"recordRefusals"`
	RegulationLabel *string `json:"regulationLabel,omitempty"`
	RequireCaptcha  bool    `json:"requireCaptcha"`
	// Whether consent-status answers a caller without an identity token.
	SkipIfGranted    bool              `json:"skipIfGranted"`
	StatementByLang  map[string]string `json:"statementByLang,omitempty"`
	Success          bool              `json:"success"`
	Token            string            `json:"token"`
	TurnstileSiteKey *string           `json:"turnstileSiteKey,omitempty"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentPointRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentPointRequiredFields = []string{"branding", "consentItems", "consentVariant", "content", "defaultLanguage", "dir", "identifierType", "isRtl", "lang", "languages", "mode", "recordRefusals", "requireCaptcha", "skipIfGranted", "success", "token"}

// RequiredFields returns a copy of ConsentPointRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentPoint) RequiredFields() []string {
	return append([]string(nil), ConsentPointRequiredFields...)
}

// ConsentPointNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentPointNonNullFields = []string{"branding", "consentItems", "consentVariant", "content", "defaultLanguage", "dir", "identifierType", "isRtl", "lang", "languages", "mode", "recordRefusals", "requireCaptcha", "skipIfGranted", "success", "token"}

// NonNullFields returns a copy of ConsentPointNonNullFields.
func (ConsentPoint) NonNullFields() []string {
	return append([]string(nil), ConsentPointNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentPoint) UnmarshalJSON(data []byte) error {
	type plain ConsentPoint
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"branding", "childrenStatementByLang", "consentItems", "consentVariant", "content", "defaultCountry", "defaultLanguage", "dir", "disabledStatementByLang", "fiduciaryLabel", "guardianVerificationStrict", "identifierType", "identityVerificationEnabled", "isRtl", "kiosk", "lang", "languages", "minKioskVersion", "mode", "noticeByLang", "noticeUrl", "preferenceCenterUrl", "purposes", "readAloud", "recordRefusals", "regulationLabel", "requireCaptcha", "skipIfGranted", "statementByLang", "success", "token", "turnstileSiteKey"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentPoint) MarshalJSON() ([]byte, error) {
	type plain ConsentPoint
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentPointBranding struct {
	CompanyName  *string        `json:"companyName,omitempty"`
	LogoURL      *string        `json:"logoUrl,omitempty"`
	Presentation map[string]any `json:"presentation,omitempty"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentPointBrandingRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentPointBrandingRequiredFields = []string{}

// RequiredFields returns a copy of ConsentPointBrandingRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentPointBranding) RequiredFields() []string {
	return append([]string(nil), ConsentPointBrandingRequiredFields...)
}

// ConsentPointBrandingNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentPointBrandingNonNullFields = []string{}

// NonNullFields returns a copy of ConsentPointBrandingNonNullFields.
func (ConsentPointBranding) NonNullFields() []string {
	return append([]string(nil), ConsentPointBrandingNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentPointBranding) UnmarshalJSON(data []byte) error {
	type plain ConsentPointBranding
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"companyName", "logoUrl", "presentation"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentPointBranding) MarshalJSON() ([]byte, error) {
	type plain ConsentPointBranding
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentPointContent struct {
	ChildrenStatement *string                `json:"childrenStatement,omitempty"`
	ConsentItems      []ConsentPointItem     `json:"consentItems"`
	Contact           map[string]any         `json:"contact,omitempty"`
	CustomTags        map[string]any         `json:"customTags,omitempty"`
	DPO               ConsentPointContentDpo `json:"dpo"`
	Intro             string                 `json:"intro"`
	PersonalData      []string               `json:"personalData"`
	PurposeText       string                 `json:"purposeText"`
	RetentionText     *string                `json:"retentionText,omitempty"`
	Rights            []string               `json:"rights"`
	Statement         *string                `json:"statement"`
	Subtitle          string                 `json:"subtitle"`
	UI                map[string]any         `json:"ui,omitempty"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentPointContentRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentPointContentRequiredFields = []string{"consentItems", "dpo", "intro", "personalData", "purposeText", "rights", "statement", "subtitle"}

// RequiredFields returns a copy of ConsentPointContentRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentPointContent) RequiredFields() []string {
	return append([]string(nil), ConsentPointContentRequiredFields...)
}

// ConsentPointContentNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentPointContentNonNullFields = []string{"consentItems", "dpo", "intro", "personalData", "purposeText", "rights", "subtitle"}

// NonNullFields returns a copy of ConsentPointContentNonNullFields.
func (ConsentPointContent) NonNullFields() []string {
	return append([]string(nil), ConsentPointContentNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentPointContent) UnmarshalJSON(data []byte) error {
	type plain ConsentPointContent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"childrenStatement", "consentItems", "contact", "customTags", "dpo", "intro", "personalData", "purposeText", "retentionText", "rights", "statement", "subtitle", "ui"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentPointContent) MarshalJSON() ([]byte, error) {
	type plain ConsentPointContent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentPointContentDpo struct {
	Email *string `json:"email,omitempty"`
	Name  *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

// ConsentPointContentDpoRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentPointContentDpoRequiredFields = []string{}

// RequiredFields returns a copy of ConsentPointContentDpoRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentPointContentDpo) RequiredFields() []string {
	return append([]string(nil), ConsentPointContentDpoRequiredFields...)
}

// ConsentPointContentDpoNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentPointContentDpoNonNullFields = []string{}

// NonNullFields returns a copy of ConsentPointContentDpoNonNullFields.
func (ConsentPointContentDpo) NonNullFields() []string {
	return append([]string(nil), ConsentPointContentDpoNonNullFields...)
}

type ConsentPointItem struct {
	// The key to use in consentItemConsents.
	ConsentItemID string   `json:"consent_item_id"`
	DataItems     []string `json:"data_items"`
	Description   string   `json:"description"`
	// True when the consent cannot be recorded without this item granted. A marketing item is never required.
	IsRequired bool   `json:"is_required"`
	Label      string `json:"label"`
}

// ConsentPointItemRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentPointItemRequiredFields = []string{"consent_item_id", "data_items", "description", "is_required", "label"}

// RequiredFields returns a copy of ConsentPointItemRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentPointItem) RequiredFields() []string {
	return append([]string(nil), ConsentPointItemRequiredFields...)
}

// ConsentPointItemNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentPointItemNonNullFields = []string{"consent_item_id", "description", "is_required", "label"}

// NonNullFields returns a copy of ConsentPointItemNonNullFields.
func (ConsentPointItem) NonNullFields() []string {
	return append([]string(nil), ConsentPointItemNonNullFields...)
}

type ConsentPointLanguage struct {
	Code  string `json:"code"`
	IsRTL bool   `json:"isRtl"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentPointLanguageRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentPointLanguageRequiredFields = []string{"code", "isRtl"}

// RequiredFields returns a copy of ConsentPointLanguageRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentPointLanguage) RequiredFields() []string {
	return append([]string(nil), ConsentPointLanguageRequiredFields...)
}

// ConsentPointLanguageNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentPointLanguageNonNullFields = []string{"code", "isRtl"}

// NonNullFields returns a copy of ConsentPointLanguageNonNullFields.
func (ConsentPointLanguage) NonNullFields() []string {
	return append([]string(nil), ConsentPointLanguageNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentPointLanguage) UnmarshalJSON(data []byte) error {
	type plain ConsentPointLanguage
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"code", "isRtl"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentPointLanguage) MarshalJSON() ([]byte, error) {
	type plain ConsentPointLanguage
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentStatusRequest struct {
	// Browser callers without an identityToken, after a 428.
	CaptchaToken *string `json:"captchaToken,omitempty"`
	// Accepted in place of identifier on an email page.
	Email *string `json:"email,omitempty"`
	// The person's email or phone number, whichever the consent page identifies people by. A server sends a phone number in E.164 form.
	Identifier *string `json:"identifier,omitempty"`
	// A v2 identity token for this identifier and consent point. Required from a server.
	IdentityToken *string `json:"identityToken,omitempty"`
	// Accepted in place of identifier on a phone page.
	Phone *string `json:"phone,omitempty"`
	// Two-letter country code for a phone number sent without its country code.
	PhoneCountry *string `json:"phoneCountry,omitempty"`
	// Which of the consent page's redirects to return as redirectUrl. Used only when the identity token verifies.
	Redirect *string `json:"redirect,omitempty"`
	// The consent point token of the consent page.
	Token string `json:"token"`
}

// ConsentStatusRequestRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentStatusRequestRequiredFields = []string{"token"}

// RequiredFields returns a copy of ConsentStatusRequestRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentStatusRequest) RequiredFields() []string {
	return append([]string(nil), ConsentStatusRequestRequiredFields...)
}

// ConsentStatusRequestNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentStatusRequestNonNullFields = []string{"token"}

// NonNullFields returns a copy of ConsentStatusRequestNonNullFields.
func (ConsentStatusRequest) NonNullFields() []string {
	return append([]string(nil), ConsentStatusRequestNonNullFields...)
}

type ConsentStatusResponse struct {
	// Only when skip is true and the identity token verified.
	ConsentID *string `json:"consentId,omitempty"`
	// Only when skip is true and the identity token verified.
	RedirectURL *string `json:"redirectUrl,omitempty"`
	// True when the person already holds a current consent with every required item granted.
	Skip    bool `json:"skip"`
	Success bool `json:"success"`
}

// ConsentStatusResponseRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentStatusResponseRequiredFields = []string{"skip", "success"}

// RequiredFields returns a copy of ConsentStatusResponseRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentStatusResponse) RequiredFields() []string {
	return append([]string(nil), ConsentStatusResponseRequiredFields...)
}

// ConsentStatusResponseNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentStatusResponseNonNullFields = []string{"skip", "success"}

// NonNullFields returns a copy of ConsentStatusResponseNonNullFields.
func (ConsentStatusResponse) NonNullFields() []string {
	return append([]string(nil), ConsentStatusResponseNonNullFields...)
}

// ConsentUpdatedEvent: The consent.updated webhook.
type ConsentUpdatedEvent struct {
	Data     ConsentWebhookData   `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentUpdatedEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentUpdatedEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of ConsentUpdatedEventRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentUpdatedEvent) RequiredFields() []string {
	return append([]string(nil), ConsentUpdatedEventRequiredFields...)
}

// ConsentUpdatedEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentUpdatedEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of ConsentUpdatedEventNonNullFields.
func (ConsentUpdatedEvent) NonNullFields() []string {
	return append([]string(nil), ConsentUpdatedEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentUpdatedEvent) UnmarshalJSON(data []byte) error {
	type plain ConsentUpdatedEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentUpdatedEvent) MarshalJSON() ([]byte, error) {
	type plain ConsentUpdatedEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentWebhookChanges struct {
	// Category codes whose decision changed.
	Categories []string `json:"categories"`
	// Channel codes whose decision changed.
	Channels []string `json:"channels"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookChangesRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookChangesRequiredFields = []string{"categories", "channels"}

// RequiredFields returns a copy of ConsentWebhookChangesRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookChanges) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookChangesRequiredFields...)
}

// ConsentWebhookChangesNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookChangesNonNullFields = []string{"categories", "channels"}

// NonNullFields returns a copy of ConsentWebhookChangesNonNullFields.
func (ConsentWebhookChanges) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookChangesNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookChanges) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookChanges
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"categories", "channels"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookChanges) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookChanges
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentWebhookCodeDecision struct {
	Code   string                `json:"code"`
	Status WebhookDecisionStatus `json:"status"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookCodeDecisionRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookCodeDecisionRequiredFields = []string{"code", "status"}

// RequiredFields returns a copy of ConsentWebhookCodeDecisionRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookCodeDecision) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookCodeDecisionRequiredFields...)
}

// ConsentWebhookCodeDecisionNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookCodeDecisionNonNullFields = []string{"code", "status"}

// NonNullFields returns a copy of ConsentWebhookCodeDecisionNonNullFields.
func (ConsentWebhookCodeDecision) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookCodeDecisionNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookCodeDecision) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookCodeDecision
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"code", "status"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookCodeDecision) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookCodeDecision
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// ConsentWebhookData: The data of a consent.* webhook. Data-blind: identifiers arrive only as hashes.
type ConsentWebhookData struct {
	AuditLogID      string                `json:"audit_log_id"`
	ChangeSource    *string               `json:"change_source"`
	Changed         ConsentWebhookChanges `json:"changed"`
	ConsentMethod   *string               `json:"consent_method"`
	ConsentPageID   *string               `json:"consent_page_id"`
	ConsentRecordID string                `json:"consent_record_id"`
	ConsentedAt     string                `json:"consented_at"`
	// The cookie notice version the person saw.
	CookieNotice     *ConsentWebhookNotice   `json:"cookie_notice"`
	Decisions        ConsentWebhookDecisions `json:"decisions"`
	ExpiresAt        *string                 `json:"expires_at"`
	FirstConsentedAt *string                 `json:"first_consented_at"`
	GeoCountry       *string                 `json:"geo_country"`
	// The privacy notice version the person saw.
	PrivacyNotice *ConsentWebhookNotice `json:"privacy_notice"`
	Proof         ConsentWebhookProof   `json:"proof"`
	PropertyID    string                `json:"property_id"`
	// The property's public key.
	PropertyKey       string  `json:"property_key"`
	RegulationApplied *string `json:"regulation_applied"`
	SubjectEmailHash  *string `json:"subject_email_hash"`
	// The pseudonymous subject key.
	SubjectID        string  `json:"subject_id"`
	SubjectPhoneHash *string `json:"subject_phone_hash"`
	SubjectType      *string `json:"subject_type"`
	// The record this one replaced, on consent.updated and consent.withdrawn.
	SupersedesRecordID *string `json:"supersedes_record_id"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookDataRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookDataRequiredFields = []string{"audit_log_id", "change_source", "changed", "consent_method", "consent_page_id", "consent_record_id", "consented_at", "cookie_notice", "decisions", "expires_at", "first_consented_at", "geo_country", "privacy_notice", "proof", "property_id", "property_key", "regulation_applied", "subject_email_hash", "subject_id", "subject_phone_hash", "subject_type", "supersedes_record_id"}

// RequiredFields returns a copy of ConsentWebhookDataRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookData) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookDataRequiredFields...)
}

// ConsentWebhookDataNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookDataNonNullFields = []string{"audit_log_id", "changed", "consent_record_id", "consented_at", "decisions", "proof", "property_id", "property_key", "subject_id"}

// NonNullFields returns a copy of ConsentWebhookDataNonNullFields.
func (ConsentWebhookData) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookDataNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookData) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookData
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"audit_log_id", "change_source", "changed", "consent_method", "consent_page_id", "consent_record_id", "consented_at", "cookie_notice", "decisions", "expires_at", "first_consented_at", "geo_country", "privacy_notice", "proof", "property_id", "property_key", "regulation_applied", "subject_email_hash", "subject_id", "subject_phone_hash", "subject_type", "supersedes_record_id"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookData) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookData
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentWebhookDecisions struct {
	Categories []ConsentWebhookCodeDecision    `json:"categories"`
	Channels   []ConsentWebhookCodeDecision    `json:"channels"`
	Purposes   []ConsentWebhookPurposeDecision `json:"purposes"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookDecisionsRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookDecisionsRequiredFields = []string{"categories", "channels", "purposes"}

// RequiredFields returns a copy of ConsentWebhookDecisionsRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookDecisions) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookDecisionsRequiredFields...)
}

// ConsentWebhookDecisionsNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookDecisionsNonNullFields = []string{"categories", "channels", "purposes"}

// NonNullFields returns a copy of ConsentWebhookDecisionsNonNullFields.
func (ConsentWebhookDecisions) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookDecisionsNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookDecisions) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookDecisions
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"categories", "channels", "purposes"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookDecisions) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookDecisions
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// ConsentWebhookEvent: Any consent.* webhook.
type ConsentWebhookEvent struct {
	Data     ConsentWebhookData   `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	// The event type. Kept a string so a receiver built today still parses an event type added later.
	Type string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of ConsentWebhookEventRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookEvent) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookEventRequiredFields...)
}

// ConsentWebhookEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of ConsentWebhookEventNonNullFields.
func (ConsentWebhookEvent) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookEvent) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookEvent) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentWebhookNotice struct {
	ID      string `json:"id"`
	Version *int64 `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookNoticeRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookNoticeRequiredFields = []string{"id", "version"}

// RequiredFields returns a copy of ConsentWebhookNoticeRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookNotice) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookNoticeRequiredFields...)
}

// ConsentWebhookNoticeNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookNoticeNonNullFields = []string{"id"}

// NonNullFields returns a copy of ConsentWebhookNoticeNonNullFields.
func (ConsentWebhookNotice) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookNoticeNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookNotice) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookNotice
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"id", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookNotice) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookNotice
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentWebhookProof struct {
	Hash         string  `json:"hash"`
	PreviousHash *string `json:"previous_hash"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookProofRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookProofRequiredFields = []string{"hash", "previous_hash"}

// RequiredFields returns a copy of ConsentWebhookProofRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookProof) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookProofRequiredFields...)
}

// ConsentWebhookProofNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookProofNonNullFields = []string{"hash"}

// NonNullFields returns a copy of ConsentWebhookProofNonNullFields.
func (ConsentWebhookProof) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookProofNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookProof) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookProof
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"hash", "previous_hash"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookProof) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookProof
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type ConsentWebhookPurposeDecision struct {
	ConsentItemID string                `json:"consent_item_id"`
	IsRequired    *bool                 `json:"is_required"`
	Label         *string               `json:"label"`
	Status        WebhookDecisionStatus `json:"status"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWebhookPurposeDecisionRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWebhookPurposeDecisionRequiredFields = []string{"consent_item_id", "is_required", "label", "status"}

// RequiredFields returns a copy of ConsentWebhookPurposeDecisionRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWebhookPurposeDecision) RequiredFields() []string {
	return append([]string(nil), ConsentWebhookPurposeDecisionRequiredFields...)
}

// ConsentWebhookPurposeDecisionNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWebhookPurposeDecisionNonNullFields = []string{"consent_item_id", "status"}

// NonNullFields returns a copy of ConsentWebhookPurposeDecisionNonNullFields.
func (ConsentWebhookPurposeDecision) NonNullFields() []string {
	return append([]string(nil), ConsentWebhookPurposeDecisionNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWebhookPurposeDecision) UnmarshalJSON(data []byte) error {
	type plain ConsentWebhookPurposeDecision
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"consent_item_id", "is_required", "label", "status"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWebhookPurposeDecision) MarshalJSON() ([]byte, error) {
	type plain ConsentWebhookPurposeDecision
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// ConsentWithdrawnEvent: The consent.withdrawn webhook.
type ConsentWithdrawnEvent struct {
	Data     ConsentWebhookData   `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// ConsentWithdrawnEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ConsentWithdrawnEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of ConsentWithdrawnEventRequiredFields, so an SDK can ask any model for its required keys.
func (ConsentWithdrawnEvent) RequiredFields() []string {
	return append([]string(nil), ConsentWithdrawnEventRequiredFields...)
}

// ConsentWithdrawnEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ConsentWithdrawnEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of ConsentWithdrawnEventNonNullFields.
func (ConsentWithdrawnEvent) NonNullFields() []string {
	return append([]string(nil), ConsentWithdrawnEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *ConsentWithdrawnEvent) UnmarshalJSON(data []byte) error {
	type plain ConsentWithdrawnEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m ConsentWithdrawnEvent) MarshalJSON() ([]byte, error) {
	type plain ConsentWithdrawnEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// DsrAssignedEvent: The dsr.assigned webhook.
type DsrAssignedEvent struct {
	Data     DsrWebhookData       `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrAssignedEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrAssignedEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of DsrAssignedEventRequiredFields, so an SDK can ask any model for its required keys.
func (DsrAssignedEvent) RequiredFields() []string {
	return append([]string(nil), DsrAssignedEventRequiredFields...)
}

// DsrAssignedEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrAssignedEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of DsrAssignedEventNonNullFields.
func (DsrAssignedEvent) NonNullFields() []string {
	return append([]string(nil), DsrAssignedEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrAssignedEvent) UnmarshalJSON(data []byte) error {
	type plain DsrAssignedEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrAssignedEvent) MarshalJSON() ([]byte, error) {
	type plain DsrAssignedEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// DsrCreatedEvent: The dsr.created webhook.
type DsrCreatedEvent struct {
	Data     DsrWebhookData       `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrCreatedEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrCreatedEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of DsrCreatedEventRequiredFields, so an SDK can ask any model for its required keys.
func (DsrCreatedEvent) RequiredFields() []string {
	return append([]string(nil), DsrCreatedEventRequiredFields...)
}

// DsrCreatedEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrCreatedEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of DsrCreatedEventNonNullFields.
func (DsrCreatedEvent) NonNullFields() []string {
	return append([]string(nil), DsrCreatedEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrCreatedEvent) UnmarshalJSON(data []byte) error {
	type plain DsrCreatedEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrCreatedEvent) MarshalJSON() ([]byte, error) {
	type plain DsrCreatedEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// DsrOverdueEvent: The dsr.overdue webhook.
type DsrOverdueEvent struct {
	Data     DsrWebhookData       `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrOverdueEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrOverdueEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of DsrOverdueEventRequiredFields, so an SDK can ask any model for its required keys.
func (DsrOverdueEvent) RequiredFields() []string {
	return append([]string(nil), DsrOverdueEventRequiredFields...)
}

// DsrOverdueEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrOverdueEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of DsrOverdueEventNonNullFields.
func (DsrOverdueEvent) NonNullFields() []string {
	return append([]string(nil), DsrOverdueEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrOverdueEvent) UnmarshalJSON(data []byte) error {
	type plain DsrOverdueEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrOverdueEvent) MarshalJSON() ([]byte, error) {
	type plain DsrOverdueEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// DsrStatusChangedEvent: The dsr.status_changed webhook.
type DsrStatusChangedEvent struct {
	Data     DsrWebhookData       `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	Type   string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrStatusChangedEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrStatusChangedEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of DsrStatusChangedEventRequiredFields, so an SDK can ask any model for its required keys.
func (DsrStatusChangedEvent) RequiredFields() []string {
	return append([]string(nil), DsrStatusChangedEventRequiredFields...)
}

// DsrStatusChangedEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrStatusChangedEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of DsrStatusChangedEventNonNullFields.
func (DsrStatusChangedEvent) NonNullFields() []string {
	return append([]string(nil), DsrStatusChangedEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrStatusChangedEvent) UnmarshalJSON(data []byte) error {
	type plain DsrStatusChangedEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrStatusChangedEvent) MarshalJSON() ([]byte, error) {
	type plain DsrStatusChangedEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// DsrWebhookData: The data of a dsr.* webhook. subject and details carry personal data only for an endpoint whose Admin turned it on.
type DsrWebhookData struct {
	AssigneeID *string `json:"assignee_id"`
	Country    *string `json:"country"`
	// On dsr.overdue.
	DaysOpen *int64 `json:"days_open,omitempty"`
	// The request details as submitted, with personal data on.
	Details *string `json:"details,omitempty"`
	DsrID   string  `json:"dsr_id"`
	// On dsr.overdue.
	DueDays *int64 `json:"due_days,omitempty"`
	// On dsr.assigned.
	PreviousAssigneeID *string `json:"previous_assignee_id,omitempty"`
	// On dsr.status_changed.
	PreviousStatus *string               `json:"previous_status,omitempty"`
	Regulation     *DsrWebhookRegulation `json:"regulation"`
	// The reference the person was given.
	RequestID        *string            `json:"request_id"`
	RequestType      string             `json:"request_type"`
	Status           *string            `json:"status"`
	Subject          *DsrWebhookSubject `json:"subject"`
	SubjectEmailHash *string            `json:"subject_email_hash"`
	// Not sent on dsr.overdue.
	SubjectRelationship *string `json:"subject_relationship,omitempty"`
	// Not sent on dsr.overdue.
	SubjectType *string `json:"subject_type,omitempty"`
	SubmittedAt *string `json:"submitted_at"`
	// Not sent on dsr.overdue.
	UpdatedAt *string `json:"updated_at,omitempty"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrWebhookDataRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrWebhookDataRequiredFields = []string{"assignee_id", "country", "dsr_id", "regulation", "request_id", "request_type", "status", "subject", "subject_email_hash", "submitted_at"}

// RequiredFields returns a copy of DsrWebhookDataRequiredFields, so an SDK can ask any model for its required keys.
func (DsrWebhookData) RequiredFields() []string {
	return append([]string(nil), DsrWebhookDataRequiredFields...)
}

// DsrWebhookDataNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrWebhookDataNonNullFields = []string{"dsr_id", "request_type"}

// NonNullFields returns a copy of DsrWebhookDataNonNullFields.
func (DsrWebhookData) NonNullFields() []string {
	return append([]string(nil), DsrWebhookDataNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrWebhookData) UnmarshalJSON(data []byte) error {
	type plain DsrWebhookData
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"assignee_id", "country", "days_open", "details", "dsr_id", "due_days", "previous_assignee_id", "previous_status", "regulation", "request_id", "request_type", "status", "subject", "subject_email_hash", "subject_relationship", "subject_type", "submitted_at", "updated_at"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrWebhookData) MarshalJSON() ([]byte, error) {
	type plain DsrWebhookData
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// DsrWebhookEvent: Any dsr.* webhook.
type DsrWebhookEvent struct {
	Data     DsrWebhookData       `json:"data"`
	Delivery WebhookEventDelivery `json:"delivery"`
	// The event id; the same on every retry and replay, so a receiver can drop duplicates.
	ID             string `json:"id"`
	OccurredAt     string `json:"occurred_at"`
	OrganizationID string `json:"organization_id"`
	// Where the event was raised: "database" for an event raised when a record changes.
	Origin string `json:"origin"`
	SentAt string `json:"sent_at"`
	Source string `json:"source"`
	// The event type. Kept a string so a receiver built today still parses an event type added later.
	Type string `json:"type"`
	// The webhook contract version, a date in YYYY-MM-DD form. A new version is announced when the contract changes.
	Version string `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrWebhookEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrWebhookEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of DsrWebhookEventRequiredFields, so an SDK can ask any model for its required keys.
func (DsrWebhookEvent) RequiredFields() []string {
	return append([]string(nil), DsrWebhookEventRequiredFields...)
}

// DsrWebhookEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrWebhookEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of DsrWebhookEventNonNullFields.
func (DsrWebhookEvent) NonNullFields() []string {
	return append([]string(nil), DsrWebhookEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrWebhookEvent) UnmarshalJSON(data []byte) error {
	type plain DsrWebhookEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrWebhookEvent) MarshalJSON() ([]byte, error) {
	type plain DsrWebhookEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type DsrWebhookRegulation struct {
	Code string `json:"code"`
	ID   string `json:"id"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrWebhookRegulationRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrWebhookRegulationRequiredFields = []string{"code", "id"}

// RequiredFields returns a copy of DsrWebhookRegulationRequiredFields, so an SDK can ask any model for its required keys.
func (DsrWebhookRegulation) RequiredFields() []string {
	return append([]string(nil), DsrWebhookRegulationRequiredFields...)
}

// DsrWebhookRegulationNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrWebhookRegulationNonNullFields = []string{"code", "id"}

// NonNullFields returns a copy of DsrWebhookRegulationNonNullFields.
func (DsrWebhookRegulation) NonNullFields() []string {
	return append([]string(nil), DsrWebhookRegulationNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrWebhookRegulation) UnmarshalJSON(data []byte) error {
	type plain DsrWebhookRegulation
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"code", "id"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrWebhookRegulation) MarshalJSON() ([]byte, error) {
	type plain DsrWebhookRegulation
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type DsrWebhookSubject struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// DsrWebhookSubjectRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var DsrWebhookSubjectRequiredFields = []string{"email", "first_name", "last_name"}

// RequiredFields returns a copy of DsrWebhookSubjectRequiredFields, so an SDK can ask any model for its required keys.
func (DsrWebhookSubject) RequiredFields() []string {
	return append([]string(nil), DsrWebhookSubjectRequiredFields...)
}

// DsrWebhookSubjectNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var DsrWebhookSubjectNonNullFields = []string{"email", "first_name", "last_name"}

// NonNullFields returns a copy of DsrWebhookSubjectNonNullFields.
func (DsrWebhookSubject) NonNullFields() []string {
	return append([]string(nil), DsrWebhookSubjectNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *DsrWebhookSubject) UnmarshalJSON(data []byte) error {
	type plain DsrWebhookSubject
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"email", "first_name", "last_name"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m DsrWebhookSubject) MarshalJSON() ([]byte, error) {
	type plain DsrWebhookSubject
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type InboundEvent struct {
	// Consent events: consent item ID to true (granted) or false (withdrawn).
	Decisions map[string]bool `json:"decisions,omitempty"`
	// Your own ID for the event. A resend with the same ID is not applied twice.
	EventID string `json:"event_id"`
	// Consent events: the person, by email or phone number.
	Identifier *InboundIdentifier `json:"identifier,omitempty"`
	// When it happened in your system. Defaults to now.
	OccurredAt *string `json:"occurred_at,omitempty"`
	// dsr.status_update: the ID ConsentIQ shows for the request, such as DSR-0042.
	RequestID *string `json:"request_id,omitempty"`
	// dsr.status_update: the new status.
	Status *InboundDsrStatus `json:"status,omitempty"`
	// The endpoint must be set to accept this type.
	Type InboundEventType `json:"type"`
}

// InboundEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var InboundEventRequiredFields = []string{"event_id", "type"}

// RequiredFields returns a copy of InboundEventRequiredFields, so an SDK can ask any model for its required keys.
func (InboundEvent) RequiredFields() []string {
	return append([]string(nil), InboundEventRequiredFields...)
}

// InboundEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var InboundEventNonNullFields = []string{"event_id", "type"}

// NonNullFields returns a copy of InboundEventNonNullFields.
func (InboundEvent) NonNullFields() []string {
	return append([]string(nil), InboundEventNonNullFields...)
}

type InboundIdentifier struct {
	Type  IdentifierType `json:"type"`
	Value string         `json:"value"`
}

// InboundIdentifierRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var InboundIdentifierRequiredFields = []string{"type", "value"}

// RequiredFields returns a copy of InboundIdentifierRequiredFields, so an SDK can ask any model for its required keys.
func (InboundIdentifier) RequiredFields() []string {
	return append([]string(nil), InboundIdentifierRequiredFields...)
}

// InboundIdentifierNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var InboundIdentifierNonNullFields = []string{"type", "value"}

// NonNullFields returns a copy of InboundIdentifierNonNullFields.
func (InboundIdentifier) NonNullFields() []string {
	return append([]string(nil), InboundIdentifierNonNullFields...)
}

type InboundResponse struct {
	Duplicate *bool `json:"duplicate,omitempty"`
	// ConsentIQ's ID for the event.
	EventID string        `json:"event_id"`
	Status  InboundStatus `json:"status"`
	Success bool          `json:"success"`
}

// InboundResponseRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var InboundResponseRequiredFields = []string{"event_id", "status", "success"}

// RequiredFields returns a copy of InboundResponseRequiredFields, so an SDK can ask any model for its required keys.
func (InboundResponse) RequiredFields() []string {
	return append([]string(nil), InboundResponseRequiredFields...)
}

// InboundResponseNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var InboundResponseNonNullFields = []string{"event_id", "status", "success"}

// NonNullFields returns a copy of InboundResponseNonNullFields.
func (InboundResponse) NonNullFields() []string {
	return append([]string(nil), InboundResponseNonNullFields...)
}

// Problem: An RFC 9457 problem details body. Its HTTP status always matches errorCode.
type Problem struct {
	Code *ConflictCode `json:"code,omitempty"`
	// What went wrong, in a sentence.
	Detail string `json:"detail"`
	// The same text as detail, kept for clients that read it, or an ErrorReason.
	Error string `json:"error"`
	// A stable code to branch on.
	ErrorCode ErrorCode `json:"errorCode"`
	// The request field at fault, when there is one.
	Field *string `json:"field,omitempty"`
	// The HTTP status code.
	Status  int64 `json:"status"`
	Success bool  `json:"success"`
	// The HTTP status phrase, for example Not Found.
	Title string `json:"title"`
	Type  string `json:"type"`
}

// ProblemRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var ProblemRequiredFields = []string{"detail", "error", "errorCode", "status", "success", "title", "type"}

// RequiredFields returns a copy of ProblemRequiredFields, so an SDK can ask any model for its required keys.
func (Problem) RequiredFields() []string {
	return append([]string(nil), ProblemRequiredFields...)
}

// ProblemNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var ProblemNonNullFields = []string{"detail", "error", "errorCode", "status", "success", "title", "type"}

// NonNullFields returns a copy of ProblemNonNullFields.
func (Problem) NonNullFields() []string {
	return append([]string(nil), ProblemNonNullFields...)
}

type WebhookDeliveryInfo struct {
	ID string `json:"id"`
	// Null when the test is sent before the endpoint is saved.
	SubscriptionID *string `json:"subscription_id"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// WebhookDeliveryInfoRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var WebhookDeliveryInfoRequiredFields = []string{"id", "subscription_id"}

// RequiredFields returns a copy of WebhookDeliveryInfoRequiredFields, so an SDK can ask any model for its required keys.
func (WebhookDeliveryInfo) RequiredFields() []string {
	return append([]string(nil), WebhookDeliveryInfoRequiredFields...)
}

// WebhookDeliveryInfoNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var WebhookDeliveryInfoNonNullFields = []string{"id"}

// NonNullFields returns a copy of WebhookDeliveryInfoNonNullFields.
func (WebhookDeliveryInfo) NonNullFields() []string {
	return append([]string(nil), WebhookDeliveryInfoNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *WebhookDeliveryInfo) UnmarshalJSON(data []byte) error {
	type plain WebhookDeliveryInfo
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"id", "subscription_id"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m WebhookDeliveryInfo) MarshalJSON() ([]byte, error) {
	type plain WebhookDeliveryInfo
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// WebhookEvent: Any webhook, read without knowing its type: the fallback for an event type added after this SDK was built.
type WebhookEvent struct {
	Data           map[string]any       `json:"data"`
	Delivery       *WebhookDeliveryInfo `json:"delivery,omitempty"`
	ID             string               `json:"id"`
	OccurredAt     string               `json:"occurred_at"`
	OrganizationID string               `json:"organization_id"`
	Origin         *string              `json:"origin,omitempty"`
	SentAt         *string              `json:"sent_at,omitempty"`
	Source         string               `json:"source"`
	Type           string               `json:"type"`
	Version        string               `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// WebhookEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var WebhookEventRequiredFields = []string{"data", "id", "occurred_at", "organization_id", "source", "type", "version"}

// RequiredFields returns a copy of WebhookEventRequiredFields, so an SDK can ask any model for its required keys.
func (WebhookEvent) RequiredFields() []string {
	return append([]string(nil), WebhookEventRequiredFields...)
}

// WebhookEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var WebhookEventNonNullFields = []string{"data", "id", "occurred_at", "organization_id", "source", "type", "version"}

// NonNullFields returns a copy of WebhookEventNonNullFields.
func (WebhookEvent) NonNullFields() []string {
	return append([]string(nil), WebhookEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *WebhookEvent) UnmarshalJSON(data []byte) error {
	type plain WebhookEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m WebhookEvent) MarshalJSON() ([]byte, error) {
	type plain WebhookEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type WebhookEventDelivery struct {
	ID             string `json:"id"`
	SubscriptionID string `json:"subscription_id"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// WebhookEventDeliveryRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var WebhookEventDeliveryRequiredFields = []string{"id", "subscription_id"}

// RequiredFields returns a copy of WebhookEventDeliveryRequiredFields, so an SDK can ask any model for its required keys.
func (WebhookEventDelivery) RequiredFields() []string {
	return append([]string(nil), WebhookEventDeliveryRequiredFields...)
}

// WebhookEventDeliveryNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var WebhookEventDeliveryNonNullFields = []string{"id", "subscription_id"}

// NonNullFields returns a copy of WebhookEventDeliveryNonNullFields.
func (WebhookEventDelivery) NonNullFields() []string {
	return append([]string(nil), WebhookEventDeliveryNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *WebhookEventDelivery) UnmarshalJSON(data []byte) error {
	type plain WebhookEventDelivery
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"id", "subscription_id"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m WebhookEventDelivery) MarshalJSON() ([]byte, error) {
	type plain WebhookEventDelivery
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

type WebhookTestData struct {
	ConsentMethod     *string `json:"consent_method,omitempty"`
	ConsentRecordID   *string `json:"consent_record_id,omitempty"`
	GeoCountry        *string `json:"geo_country,omitempty"`
	Message           string  `json:"message"`
	RegulationApplied *string `json:"regulation_applied,omitempty"`
	SubjectEmailHash  *string `json:"subject_email_hash,omitempty"`
	SubjectID         *string `json:"subject_id,omitempty"`
	Test              bool    `json:"test"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// WebhookTestDataRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var WebhookTestDataRequiredFields = []string{"message", "test"}

// RequiredFields returns a copy of WebhookTestDataRequiredFields, so an SDK can ask any model for its required keys.
func (WebhookTestData) RequiredFields() []string {
	return append([]string(nil), WebhookTestDataRequiredFields...)
}

// WebhookTestDataNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var WebhookTestDataNonNullFields = []string{"message", "test"}

// NonNullFields returns a copy of WebhookTestDataNonNullFields.
func (WebhookTestData) NonNullFields() []string {
	return append([]string(nil), WebhookTestDataNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *WebhookTestData) UnmarshalJSON(data []byte) error {
	type plain WebhookTestData
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"consent_method", "consent_record_id", "geo_country", "message", "regulation_applied", "subject_email_hash", "subject_id", "test"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m WebhookTestData) MarshalJSON() ([]byte, error) {
	type plain WebhookTestData
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}

// WebhookTestEvent: The webhook.test event, sent on demand to check an endpoint. Nobody subscribes to it.
type WebhookTestEvent struct {
	Data           WebhookTestData     `json:"data"`
	Delivery       WebhookDeliveryInfo `json:"delivery"`
	ID             string              `json:"id"`
	OccurredAt     string              `json:"occurred_at"`
	OrganizationID string              `json:"organization_id"`
	Origin         *string             `json:"origin,omitempty"`
	SentAt         string              `json:"sent_at"`
	Source         string              `json:"source"`
	Type           string              `json:"type"`
	Version        string              `json:"version"`
	// AdditionalProperties holds the fields the spec does not name, kept as received.
	AdditionalProperties map[string]json.RawMessage `json:"-"`
}

// WebhookTestEventRequiredFields: The keys this object always has, by their wire names. A required key may still hold null where the field is nullable.
var WebhookTestEventRequiredFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "sent_at", "source", "type", "version"}

// RequiredFields returns a copy of WebhookTestEventRequiredFields, so an SDK can ask any model for its required keys.
func (WebhookTestEvent) RequiredFields() []string {
	return append([]string(nil), WebhookTestEventRequiredFields...)
}

// WebhookTestEventNonNullFields: The required keys that are never null, by their wire names: the required fields the spec does not make nullable.
var WebhookTestEventNonNullFields = []string{"data", "delivery", "id", "occurred_at", "organization_id", "sent_at", "source", "type", "version"}

// NonNullFields returns a copy of WebhookTestEventNonNullFields.
func (WebhookTestEvent) NonNullFields() []string {
	return append([]string(nil), WebhookTestEventNonNullFields...)
}

// UnmarshalJSON keeps the fields the spec does not name in AdditionalProperties.
func (m *WebhookTestEvent) UnmarshalJSON(data []byte) error {
	type plain WebhookTestEvent
	if err := json.Unmarshal(data, (*plain)(m)); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range []string{"data", "delivery", "id", "occurred_at", "organization_id", "origin", "sent_at", "source", "type", "version"} {
		delete(all, key)
	}
	m.AdditionalProperties = nil
	if len(all) > 0 {
		m.AdditionalProperties = all
	}
	return nil
}

// MarshalJSON writes AdditionalProperties back beside the named fields, which win on a clash.
func (m WebhookTestEvent) MarshalJSON() ([]byte, error) {
	type plain WebhookTestEvent
	known, err := json.Marshal(plain(m))
	if err != nil || len(m.AdditionalProperties) == 0 {
		return known, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, err
	}
	for key, value := range m.AdditionalProperties {
		if _, ok := all[key]; !ok {
			all[key] = value
		}
	}
	return json.Marshal(all)
}
