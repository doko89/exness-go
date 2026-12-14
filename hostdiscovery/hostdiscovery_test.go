package hostdiscovery_test

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"testing"

	exness "github.com/doko89/exness-go"
	"github.com/doko89/exness-go/hostdiscovery"
)

func TestGetTradingAccessPoint(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Write([]byte(`{"access_point":"https://ap.example","account_id":"123456"}`))
	}))
	defer srv.Close()
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 5)
	}
	c, err := hostdiscovery.NewClient(exness.Config{APIKey: "exnsk-live-test", PrivateKey: ed25519.NewKeyFromSeed(seed), BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.GetTradingAccessPoint(context.Background(), "123456")
	if err != nil {
		t.Fatal(err)
	}
	if resp.AccessPoint != "https://ap.example" || resp.AccountID != "123456" {
		t.Fatalf("resp = %+v", resp)
	}
	if gotQuery != "account_id=123456" {
		t.Errorf("query = %q", gotQuery)
	}
}
