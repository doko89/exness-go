package account_test

import (
	"context"
	"crypto/ed25519"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	exness "github.com/doko89/exness-go"
	"github.com/doko89/exness-go/account"
)

func TestPatchLeverageAndDeposit(t *testing.T) {
	var paths []string
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 9)
	}
	c, err := account.NewClient(exness.Config{APIKey: "exnsk-live-test", PrivateKey: ed25519.NewKeyFromSeed(seed), BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.PatchAccountLeverageDesired(context.Background(), "777", account.LeverageDesiredRequest{LeverageDesired: 500}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PatchAccountExecutionType(context.Background(), "777", account.ExecutionTypeRequest{ExecutionType: "MARKET"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DepositTrialAccount(context.Background(), "777", account.TrialDepositRequest{Amount: "100.25"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"PATCH /v1/accounts/777/leverage_desired", "PATCH /v1/accounts/777/execution_type", "POST /v1/accounts/777/deposit"}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("call %d = %s want %s", i, paths[i], want[i])
		}
	}
	if bodies[2] != `{"amount":"100.25"}` {
		t.Errorf("deposit body = %s", bodies[2])
	}
}
