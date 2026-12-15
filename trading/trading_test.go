package trading_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	exness "github.com/doko89/exness-go"
	"github.com/doko89/exness-go/trading"
)

func testClient(t *testing.T, baseURL string) *trading.Client {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 7)
	}
	c, err := trading.NewClient(exness.Config{
		APIKey: "exnsk-live-test", PrivateKey: ed25519.NewKeyFromSeed(seed), BaseURL: baseURL, MaxRetries: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestOpenPositionSendsAckRequest(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(202)
		w.Write([]byte(`{"operation_id":"9001","status":"accepted"}`))
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	ack, err := c.OpenPosition(context.Background(), "123456", trading.OpenPositionRequest{
		Instrument: "EURUSD",
		Side:       "buy",
		Volume:     "0.01",
	})
	if err != nil {
		t.Fatal(err)
	}
	if ack.OperationID == nil || string(*ack.OperationID) != "9001" || ack.Status != "accepted" {
		t.Fatalf("ack = %+v", ack)
	}
	if gotPath != "/v1/trading/accounts/123456/positions" {
		t.Errorf("path = %s", gotPath)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(gotBody), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["instrument"] != "EURUSD" || sent["side"] != "buy" || sent["volume"] != "0.01" {
		t.Errorf("body = %s", gotBody)
	}
	if _, present := sent["price"]; present {
		t.Errorf("unset price must be omitted, body = %s", gotBody)
	}
}

func TestPlaceLimitOrderOmitsSltpOnlyFields(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(202)
		w.Write([]byte(`{"operation_id":"1","status":"accepted"}`))
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	_, err := c.PlaceLimitOrder(context.Background(), "123456", trading.NewLimitOrderRequest{
		Instrument: "EURUSD",
		Side:       "buy",
		Type:       "limit",
		Volume:     "0.01",
		Price:      "1.08340",
	})
	if err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(gotBody), &sent); err != nil {
		t.Fatal(err)
	}
	for _, absent := range []string{"position_id", "stop_loss_price", "take_profit_price"} {
		if _, present := sent[absent]; present {
			t.Errorf("%s must be omitted for a plain limit order, body = %s", absent, gotBody)
		}
	}
}

func TestModifyOrderNullablePrice(t *testing.T) {
	price := trading.InstrumentPriceString("1.09000")
	req := trading.ModifyOrderRequest{
		Price:           &price,
		StopLossPrice:   trading.PriceNull(), // remove SL -> JSON null
		TakeProfitPrice: trading.PriceValue("1.10000"),
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal(data, &sent); err != nil {
		t.Fatal(err)
	}
	if v, present := sent["stop_loss_price"]; !present || v != nil {
		t.Errorf("stop_loss_price must be present as null, body = %s", data)
	}
	if sent["take_profit_price"] != "1.10000" || sent["price"] != "1.09000" {
		t.Errorf("body = %s", data)
	}
	// Unset TP must be omitted entirely (not null).
	req2 := trading.ModifyOrderRequest{Price: &price}
	data2, _ := json.Marshal(req2)
	var sent2 map[string]any
	_ = json.Unmarshal(data2, &sent2)
	if _, present := sent2["take_profit_price"]; present {
		t.Errorf("unset take_profit_price must be omitted, body = %s", data2)
	}
}

func TestModifyOrderCanClearComment(t *testing.T) {
	empty := ""
	data, _ := json.Marshal(trading.ModifyOrderRequest{TakeProfitPrice: trading.PriceValue("1.1"), Comment: &empty})
	var sent map[string]any
	_ = json.Unmarshal(data, &sent)
	if v, present := sent["comment"]; !present || v != "" {
		t.Errorf("explicit empty comment must be sent, body = %s", data)
	}
	data, _ = json.Marshal(trading.ModifyOrderRequest{TakeProfitPrice: trading.PriceValue("1.1")})
	sent = nil
	_ = json.Unmarshal(data, &sent)
	if _, present := sent["comment"]; present {
		t.Errorf("unset comment must be omitted, body = %s", data)
	}
}

func TestCandleHistoryRejectsZeroCount(t *testing.T) {
	c := testClient(t, "http://127.0.0.1:1")
	zero := 0
	_, err := c.GetCandleHistory(context.Background(), "1", trading.CandleHistoryParams{
		Instrument: "EURUSD", Timeframe: "M1", From: time.Now(), Count: &zero,
	})
	if err == nil || !strings.Contains(err.Error(), "non-zero") {
		t.Fatalf("err = %v, want non-zero Count error", err)
	}
}

func TestSnapshotDecoding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"orders": [],
			"positions": [{"position_id":"55","direction":"buy","instrument":"EURUSD","volume":"0.01","state":"open","create_time":"2026-03-16T12:54:30+00:00"}],
			"account_state": {"balance":"1000.00","equity":"1001.50","used_margin":"10.00"}
		}`))
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	snap, err := c.GetTradingStateSnapshot(context.Background(), "123456")
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Positions) != 1 || snap.Positions[0].PositionID != "55" {
		t.Fatalf("positions = %+v", snap.Positions)
	}
	if snap.AccountState.Balance != "1000.00" || snap.AccountState.Equity != "1001.50" {
		t.Fatalf("account_state = %+v", snap.AccountState)
	}
}
