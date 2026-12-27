// Package consentiq is the server-side Go SDK for ConsentIQ.
//
// Record consent from your backend, check whether a person already consented, send events from
// your own systems through an inbound webhook, and verify the webhooks ConsentIQ sends you. It
// uses only the standard library, and every network call takes a [context.Context].
//
// The API's models, enums and protocol constants are in the generated package
// github.com/iqworksai/consentiq-go/spec.
//
// Keep the API key and secrets on your server. Never send them to a browser or an app.
package consentiq

// SDKVersion is this module's version, sent in the User-Agent header.
const SDKVersion = "0.1.0"
