package partnership_test

import (
	"context"
	"crypto/ed25519"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	exness "github.com/doko89/exness-go"
	"github.com/doko89/exness-go/partnership"
)

func TestGeneratedMethodsHitExpectedPaths(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	ctx := context.Background()
	calls := []func() error{
		func() error { _, err := c.GetExdPartnerWalletBalance(ctx); return err },
		func() error { _, err := c.GetCampaign(ctx, "CODE1"); return err },
		func() error { _, err := c.GetPartnerTierState(ctx); return err },
		func() error { _, err := c.ListRebateGroups(ctx, partnership.ListRebateGroupsParams{}); return err },
		func() error { return c.ArchiveReferralAgentLink(ctx, 42) },
		func() error { _, err := c.DeleteRebateGroup(ctx, 7); return err },
		func() error { return c.DeleteRebateGroupRule(ctx, 9) },
		func() error { _, err := c.GetPartnerSummary(ctx); return err },
		func() error {
			_, err := c.GetLotCommission(ctx, partnership.GetLotCommissionParams{Symbol: "EURUSD", AccountType: "raw"})
			return err
		},
	}
	for i, call := range calls {
		if err := call(); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	want := []string{
		"GET /v1/partnership/exd/partner-wallet",
		"GET /v1/partnership/campaigns/CODE1",
		"GET /v1/partnership/partner-tier/partner-state",
		"GET /v1/partnership/autorebates/groups",
		"POST /v1/partnership/referral-agent-links/42/archive",
		"DELETE /v1/partnership/autorebates/groups/7",
		"DELETE /v1/partnership/autorebates/groups/rules/9",
		"GET /v1/partnership/partner/summary",
		"GET /v1/partnership/lot-commission",
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("call %d path = %s want %s", i, paths[i], want[i])
		}
	}
}

func testClient(t *testing.T, baseURL string) *partnership.Client {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 3)
	}
	c, err := partnership.NewClient(exness.Config{
		APIKey: "exnsk-live-test", PrivateKey: ed25519.NewKeyFromSeed(seed), BaseURL: baseURL,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestListCampaignsQueryEncoding(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		if _, present := r.Header[http.CanonicalHeaderKey("EXN-IDEMPOTENCY-KEY")]; present {
			t.Error("partnership request must not send EXN-IDEMPOTENCY-KEY")
		}
		w.Write([]byte(`{"data":[{"campaign_code":"ABC","title":"T","link_count":1,"archived":false,"base_link":"https://exness.com","link_code":"L1","created":"2026-07-30T10:30:00Z","links":[],"reward_schema":"cpa"}],"totals":{"count":1}}`))
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	schema := "cpa"
	archived := false
	resp, err := c.ListCampaigns(context.Background(), partnership.ListCampaignsParams{
		RewardSchema: &schema,
		Archived:     &archived,
		PartnerCode:  []string{"P1", "P2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 || resp.Data[0].CampaignCode != "ABC" || resp.Data[0].RewardSchema != "cpa" {
		t.Fatalf("resp = %+v", resp)
	}
	for _, part := range []string{"reward_schema=cpa", "archived=false", "partner_code=P1", "partner_code=P2"} {
		if !strings.Contains(gotQuery, part) {
			t.Errorf("query %q missing %q", gotQuery, part)
		}
	}
	if strings.Count(gotQuery, "partner_code=") != 2 {
		t.Errorf("array param must repeat, query = %q", gotQuery)
	}
}

func TestCreateCampaignBody(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Write([]byte(`{"campaign_code":"NEW1","title":"Launch","link_count":0,"archived":false,"base_link":"https://exness.com","link_code":"L9","created":"2026-07-30T10:30:00Z","links":[],"reward_schema":"revenue_share"}`))
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	resp, err := c.CreateCampaign(context.Background(), partnership.CreateCampaignRequest{
		Title: "Launch",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/partnership/campaigns" {
		t.Errorf("path = %s body = %s", gotPath, gotBody)
	}
	if resp.CampaignCode != "NEW1" {
		t.Fatalf("resp = %+v", resp)
	}
}
