package consentiq_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"testing"
	"time"

	consentiq "github.com/iqworksai/consentiq-go"
	"github.com/iqworksai/consentiq-go/spec"
)

type vectorFile struct {
	IdentityToken struct {
		MaxTTLSeconds int `json:"maxTtlSeconds"`
		Normalization []struct {
			ID           string  `json:"id"`
			Input        string  `json:"input"`
			SDKMayRefuse bool    `json:"sdkMayRefuse"`
			Expected     *string `json:"expected"`
		} `json:"normalization"`
		Sign []struct {
			ID                string `json:"id"`
			Identifier        string `json:"identifier"`
			ConsentPointToken string `json:"consentPointToken"`
			Secret            string `json:"secret"`
			Now               int64  `json:"now"`
			TTLSeconds        int64  `json:"ttlSeconds"`
			Expected          string `json:"expected"`
		} `json:"sign"`
	} `json:"identityToken"`
	WebhookSignature struct {
		Header           string `json:"header"`
		ToleranceSeconds int    `json:"toleranceSeconds"`
		Sign             []struct {
			ID        string `json:"id"`
			Secret    string `json:"secret"`
			Body      string `json:"body"`
			Timestamp int64  `json:"timestamp"`
			Expected  string `json:"expected"`
		} `json:"sign"`
		Verify []struct {
			ID       string                 `json:"id"`
			Secret   string                 `json:"secret"`
			Body     string                 `json:"body"`
			Headers  map[string]headerValue `json:"headers"`
			Now      int64                  `json:"now"`
			Expected string                 `json:"expected"`
		} `json:"verify"`
	} `json:"webhookSignature"`
	IdempotencyKey struct {
		Header  string `json:"header"`
		Pattern string `json:"pattern"`
		Cases   []struct {
			Key   string `json:"key"`
			Valid bool   `json:"valid"`
		} `json:"cases"`
	} `json:"idempotencyKey"`
}

// headerValue is one header as the vectors give it: a string, or the values of a header sent more
// than once.
type headerValue []string

func (h *headerValue) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*h = headerValue{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*h = many
	return nil
}

// The pinned release holds exactly these many cases per group; a change to the pin updates them.
var expectedCounts = map[string]int{"normalization": 32, "identity-sign": 4, "webhook-sign": 3, "webhook-verify": 56, "idempotency-key": 19}

// The shared conformance vectors are checked out beside the module in CI. A missing file fails,
// because a skipped case counts as a failure.
func loadVectors(t *testing.T) vectorFile {
	t.Helper()
	path := os.Getenv("CONSENTIQ_SDK_VECTORS")
	if path == "" {
		path = "consentiq-sdk-tests/vectors/vectors.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the conformance vectors (set CONSENTIQ_SDK_VECTORS): %v", err)
	}
	var v vectorFile
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("parse the conformance vectors: %v", err)
	}
	return v
}

func TestVectors(t *testing.T) {
	v := loadVectors(t)
	ran := map[string]int{}

	if v.IdentityToken.MaxTTLSeconds != spec.IdentityTokenTTLSecondsMax {
		t.Errorf("maxTtlSeconds: vectors say %d, SDK says %d", v.IdentityToken.MaxTTLSeconds, spec.IdentityTokenTTLSecondsMax)
	}
	if v.WebhookSignature.ToleranceSeconds != spec.SignatureToleranceSeconds {
		t.Errorf("toleranceSeconds: vectors say %d, SDK says %d", v.WebhookSignature.ToleranceSeconds, spec.SignatureToleranceSeconds)
	}
	if http.CanonicalHeaderKey(v.WebhookSignature.Header) != http.CanonicalHeaderKey(spec.SignatureHeader) {
		t.Errorf("signature header: vectors say %q, SDK says %q", v.WebhookSignature.Header, spec.SignatureHeader)
	}
	if v.IdempotencyKey.Header != spec.IdempotencyHeader || v.IdempotencyKey.Pattern != spec.IdempotencyKeyPatternEcma {
		t.Errorf("idempotency key: vectors say %q %q, SDK says %q %q", v.IdempotencyKey.Header, v.IdempotencyKey.Pattern, spec.IdempotencyHeader, spec.IdempotencyKeyPatternEcma)
	}

	for _, c := range v.IdentityToken.Normalization {
		t.Run("normalization/"+c.ID, func(t *testing.T) {
			ran["normalization"]++
			got, err := consentiq.NormalizeIdentifier(c.Input)
			switch {
			case c.Expected == nil:
				if err == nil {
					t.Fatalf("NormalizeIdentifier(%q) = %q, want a refusal", c.Input, got)
				}
				if !errors.Is(err, consentiq.ErrInvalidArgument) {
					t.Fatalf("refusal does not wrap ErrInvalidArgument: %v", err)
				}
			case err != nil:
				if !c.SDKMayRefuse {
					t.Fatalf("NormalizeIdentifier(%q) refused: %v, want %q", c.Input, err, *c.Expected)
				}
			case got != *c.Expected:
				t.Fatalf("NormalizeIdentifier(%q) = %q, want %q", c.Input, got, *c.Expected)
			}
		})
	}

	for _, c := range v.IdentityToken.Sign {
		t.Run("identity-sign/"+c.ID, func(t *testing.T) {
			ran["identity-sign"]++
			got, err := consentiq.SignIdentityToken(consentiq.IdentityTokenInput{
				Identifier:        c.Identifier,
				ConsentPointToken: c.ConsentPointToken,
				Secret:            c.Secret,
				TTL:               time.Duration(c.TTLSeconds) * time.Second,
				Now:               time.Unix(c.Now, 0),
			})
			if err != nil || got != c.Expected {
				t.Fatalf("SignIdentityToken = %q, %v; want %q", got, err, c.Expected)
			}
		})
	}

	for _, c := range v.WebhookSignature.Sign {
		t.Run("webhook-sign/"+c.ID, func(t *testing.T) {
			ran["webhook-sign"]++
			got, err := consentiq.SignWebhookPayload([]byte(c.Body), c.Secret, time.Unix(c.Timestamp, 0))
			if err != nil || got != c.Expected {
				t.Fatalf("SignWebhookPayload = %q, %v; want %q", got, err, c.Expected)
			}
		})
	}

	for _, c := range v.WebhookSignature.Verify {
		t.Run("webhook-verify/"+c.ID, func(t *testing.T) {
			ran["webhook-verify"]++
			header := http.Header{}
			for name, values := range c.Headers {
				for _, value := range values {
					header.Add(name, value)
				}
			}
			event, err := consentiq.VerifyWebhook([]byte(c.Body), header, c.Secret, &consentiq.VerifyOptions{Now: time.Unix(c.Now, 0)})
			got := "ok"
			if err != nil {
				var verr *consentiq.WebhookVerificationError
				if !errors.As(err, &verr) {
					t.Fatalf("VerifyWebhook returned %v, not a *WebhookVerificationError", err)
				}
				got = string(verr.Reason)
			} else if event == nil || event.Type == "" {
				t.Fatalf("VerifyWebhook verified but returned no event type")
			}
			if got != c.Expected {
				t.Fatalf("VerifyWebhook = %s, want %s", got, c.Expected)
			}
		})
	}

	for _, c := range v.IdempotencyKey.Cases {
		t.Run("idempotency-key/"+c.Key, func(t *testing.T) {
			ran["idempotency-key"]++
			if got := consentiq.ValidIdempotencyKey(c.Key); got != c.Valid {
				t.Fatalf("ValidIdempotencyKey(%q) = %v, want %v", c.Key, got, c.Valid)
			}
		})
	}

	groups := map[string]int{
		"normalization":   len(v.IdentityToken.Normalization),
		"identity-sign":   len(v.IdentityToken.Sign),
		"webhook-sign":    len(v.WebhookSignature.Sign),
		"webhook-verify":  len(v.WebhookSignature.Verify),
		"idempotency-key": len(v.IdempotencyKey.Cases),
	}
	total := 0
	for group, want := range expectedCounts {
		if groups[group] != want || ran[group] != want {
			t.Errorf("%s: the file holds %d cases and %d ran, want %d", group, groups[group], ran[group], want)
		}
		total += ran[group]
	}
	t.Logf("%d vector cases ran", total)
}
