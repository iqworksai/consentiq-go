package consentiq_test

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"

	consentiq "github.com/iqworksai/consentiq-go"
)

func Example() {
	client, err := consentiq.New(consentiq.Options{
		BaseURL:        "https://consent.example.com",
		APIKey:         os.Getenv("CONSENTIQ_KEY"),
		IdentitySecret: os.Getenv("CONSENTIQ_IDENTITY_SECRET"),
	})
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	input := consentiq.RecordConsentInput{
		Token:          "<consent point token>",
		Email:          "person@example.com",
		Items:          map[string]bool{"<consent_item_id>": true},
		IdempotencyKey: "order-1234",
	}
	result, err := client.Consents.Record(ctx, input)
	var apiErr *consentiq.Error
	if errors.As(err, &apiErr) && apiErr.MayHaveSucceeded {
		input.IdempotencyKey = apiErr.IdempotencyKey
		// Save input and send it again later with the same key.
		return
	} else if err != nil {
		log.Fatal(err)
	}
	log.Println(result.ConsentID, result.Replayed)
}

func ExampleVerifyWebhook() {
	http.HandleFunc("/hooks/consentiq", func(w http.ResponseWriter, r *http.Request) {
		// Webhook bodies are small; the cap stops a huge body from filling memory before it is verified.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "unreadable body", http.StatusBadRequest)
			return
		}
		event, err := consentiq.VerifyWebhook(body, r.Header, os.Getenv("CONSENTIQ_WEBHOOK_SECRET"), nil)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusBadRequest)
			return
		}
		if event.IsConsentEvent() {
			if consent, err := event.ConsentEvent(); err == nil && consent != nil {
				log.Println(consent.Data.Decisions.Purposes)
			}
		}
		w.WriteHeader(http.StatusOK)
	})
}
