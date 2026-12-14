package payments_test

import (
	"context"
	"crypto/ed25519"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	exness "github.com/doko89/exness-go"
	"github.com/doko89/exness-go/payments"
)

func TestCreateAndGetTransfer(t *testing.T) {
	var gotPath, gotBody, gotIdem string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotIdem = r.Header.Get("EXN-IDEMPOTENCY-KEY")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(201)
		w.Write([]byte(`{"transfer_id":"2000000074","source":{"amount":"100.00","currency":"USD"},"destination":{"amount":"100.00","currency":"USD"}}`))
	}))
	defer srv.Close()
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 11)
	}
	c, err := payments.NewClient(exness.Config{APIKey: "exnsk-live-test", PrivateKey: ed25519.NewKeyFromSeed(seed), BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	created, err := c.CreateTransfer(context.Background(), payments.TransferRequest{
		DestinationType:    payments.TransferDestinationTypeOwnAccount,
		SourceAccount:      "111",
		DestinationAccount: "222",
		Amount:             "100.00",
	}, exness.WithIdempotencyKey("fixed-key-1"))
	if err != nil {
		t.Fatal(err)
	}
	if created.TransferID != "2000000074" || created.Source.Amount != "100.00" {
		t.Fatalf("created = %+v", created)
	}
	if gotPath != "/v1/transfers" || gotIdem != "fixed-key-1" {
		t.Errorf("path=%s idem=%q body=%s", gotPath, gotIdem, gotBody)
	}
}
