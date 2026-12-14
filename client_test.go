package exness

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func newTestKey() (ed25519.PublicKey, ed25519.PrivateKey) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 1)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	return priv.Public().(ed25519.PublicKey), priv
}

func newTestClient(t *testing.T, baseURL string, priv ed25519.PrivateKey) *Client {
	t.Helper()
	c, err := NewClient(Config{APIKey: "exnsk-live-test", PrivateKey: priv, BaseURL: baseURL, MaxRetries: 3})
	if err != nil {
		t.Fatal(err)
	}
	c.retryBase = time.Millisecond
	return c
}

// verifySigned checks one captured request against the signing contract:
// headers mirror the payload, the signature verifies over the decoded
// EXN-DATA bytes, and body_hash matches the actual body.
func verifySigned(t *testing.T, r *http.Request, body []byte, pub ed25519.PublicKey) signedPayload {
	t.Helper()
	data := r.Header.Get("EXN-DATA")
	if data == "" {
		t.Fatal("missing EXN-DATA")
	}
	raw, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		t.Fatalf("EXN-DATA is not base64url-nopad: %v", err)
	}
	var p signedPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("EXN-DATA payload: %v", err)
	}
	if p.APIKey != r.Header.Get("EXN-API-KEY") || p.APIKey != "exnsk-live-test" {
		t.Errorf("api_key mismatch: payload %q header %q", p.APIKey, r.Header.Get("EXN-API-KEY"))
	}
	if r.Header.Get("EXN-TIMESTAMP") != strconv.FormatInt(p.Timestamp, 10) {
		t.Errorf("timestamp mismatch: payload %d header %q", p.Timestamp, r.Header.Get("EXN-TIMESTAMP"))
	}
	if p.SignVersion != 1 || r.Header.Get("EXN-SIGN-VERSION") != "1" {
		t.Errorf("sign_version: payload %d header %q", p.SignVersion, r.Header.Get("EXN-SIGN-VERSION"))
	}
	if p.Method != r.Method {
		t.Errorf("method: payload %q wire %q", p.Method, r.Method)
	}
	if p.Path != r.URL.RequestURI() {
		t.Errorf("path: payload %q wire %q", p.Path, r.URL.RequestURI())
	}
	sum := sha256.Sum256(body)
	if want := base64.RawURLEncoding.EncodeToString(sum[:]); p.BodyHash != want {
		t.Errorf("body_hash: payload %q want %q", p.BodyHash, want)
	}
	sig, err := base64.RawURLEncoding.DecodeString(r.Header.Get("EXN-SIGN"))
	if err != nil {
		t.Fatalf("EXN-SIGN not base64url-nopad: %v", err)
	}
	if !ed25519.Verify(pub, raw, sig) {
		t.Error("EXN-SIGN does not verify over decoded EXN-DATA")
	}
	if _, present := r.Header[http.CanonicalHeaderKey("EXN-IDEMPOTENCY-KEY")]; present {
		if got := r.Header.Get("EXN-IDEMPOTENCY-KEY"); got != p.IdempotencyKey {
			t.Errorf("idempotency header %q != payload %q", got, p.IdempotencyKey)
		}
	}
	return p
}

func TestSignedPostAndGet(t *testing.T) {
	pub, priv := newTestKey()
	var captured []signedPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		captured = append(captured, verifySigned(t, r, body, pub))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"accepted","operation_id":"42"}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, priv)

	var ack struct {
		OperationID string `json:"operation_id"`
	}
	err := c.Do(context.Background(), Request{
		Method: "POST",
		Path:   "/v1/trading/accounts/123/positions",
		Body:   map[string]string{"instrument": "EURUSD", "side": "buy", "volume": "0.01"},
	}, &ack)
	if err != nil {
		t.Fatal(err)
	}
	if ack.OperationID != "42" {
		t.Fatalf("ack = %+v", ack)
	}
	if err := c.Do(context.Background(), Request{Method: "GET", Path: "/v1/trading/accounts/123/snapshot"}, &ack); err != nil {
		t.Fatal(err)
	}
	if len(captured) != 2 {
		t.Fatalf("captured %d requests", len(captured))
	}
	if captured[0].IdempotencyKey == "" {
		t.Error("POST must carry a generated idempotency key")
	}
	if captured[1].IdempotencyKey != "" {
		t.Errorf("GET payload idempotency_key must be empty, got %q", captured[1].IdempotencyKey)
	}
}

func TestSignedQueryPathMatchesWire(t *testing.T) {
	pub, priv := newTestKey()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifySigned(t, r, nil, pub) // payload path must equal the encoded query sent
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, priv)
	q := url.Values{"b": {"2"}, "a": {"x y"}}
	if err := c.Do(context.Background(), Request{Method: "GET", Path: "/v1/q", Query: q}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPartnershipSigningHasNoIdempotencyHeader(t *testing.T) {
	pub, priv := newTestKey()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p := verifySigned(t, r, body, pub)
		if p.IdempotencyKey != "" {
			t.Errorf("partnership payload idempotency_key must be empty, got %q", p.IdempotencyKey)
		}
		if _, present := r.Header[http.CanonicalHeaderKey("EXN-IDEMPOTENCY-KEY")]; present {
			t.Error("partnership requests must not send EXN-IDEMPOTENCY-KEY")
		}
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, priv)
	if err := c.Do(context.Background(), Request{Method: "POST", Path: "/v1/partnership/campaigns", Body: map[string]string{"title": "x"}, Partnership: true}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestNumericErrorRateLimitIsNotRetried(t *testing.T) {
	_, priv := newTestKey()
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(429)
		w.Write([]byte(`{"code":3015,"error_message":"REQUEST_RATE_LIMIT","description":"quota"}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, priv)
	err := c.Do(context.Background(), Request{Method: "GET", Path: "/v1/x"}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T %v", err, err)
	}
	if apiErr.Code != 3015 || apiErr.ErrorMessage != "REQUEST_RATE_LIMIT" || apiErr.StatusCode != 429 {
		t.Fatalf("apiErr = %+v", apiErr)
	}
	if apiErr.Retryable() {
		t.Error("REQUEST_RATE_LIMIT must not be retryable")
	}
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1", attempts)
	}
}

func TestRetryOn503ThenSuccess(t *testing.T) {
	_, priv := newTestKey()
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n < 3 {
			w.WriteHeader(503)
			w.Write([]byte(`{"code":2,"error_message":"SYSTEM_TEMPORARY_UNAVAILABLE"}`))
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, priv)
	var out struct {
		OK bool `json:"ok"`
	}
	if err := c.Do(context.Background(), Request{Method: "GET", Path: "/v1/x"}, &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || attempts != 3 {
		t.Fatalf("out=%+v attempts=%d", out, attempts)
	}
}

func TestPartnershipWriteIsNotRetried(t *testing.T) {
	_, priv := newTestKey()
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(504)
		w.Write([]byte(`{"code":"ServiceTransportError","message":"down"}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, priv)
	err := c.Do(context.Background(), Request{Method: "POST", Path: "/v1/partnership/campaigns", Body: map[string]string{"title": "x"}, Partnership: true}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.CodeString != "ServiceTransportError" {
		t.Fatalf("err = %v", err)
	}
	if !apiErr.Retryable() {
		t.Error("ServiceTransportError should be marked retryable for manual caller retry")
	}
	if attempts != 1 {
		t.Errorf("partnership write attempts = %d, want 1 (no auto-retry)", attempts)
	}
}

func TestParseAPIErrorStringEnvelope(t *testing.T) {
	e := parseAPIError(400, []byte(`{"code":"ValidationError","message":"bad","details":[{"field":"title"}]}`), "")
	if e.CodeString != "ValidationError" || e.Message != "bad" || len(e.Details) == 0 {
		t.Fatalf("e = %+v", e)
	}
	if e.Retryable() {
		t.Error("ValidationError must not be retryable")
	}
}

func TestParsePrivateKey(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(255 - i)
	}
	key := ed25519.NewKeyFromSeed(seed)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	for name, in := range map[string][]byte{
		"pkcs8 pem":   pemBytes,
		"b64url seed": []byte(base64.RawURLEncoding.EncodeToString(seed)),
		"b64 key":     []byte(base64.StdEncoding.EncodeToString(key)),
		"hex seed":    []byte(hex.EncodeToString(seed)),
		"raw seed":    seed,
		"raw key":     key,
	} {
		got, err := ParsePrivateKey(in)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !got.Equal(key) {
			t.Errorf("%s: key mismatch", name)
		}
	}
	if _, err := ParsePrivateKey([]byte("not a key")); err == nil {
		t.Error("garbage key must fail")
	}
}

func TestConfigValidation(t *testing.T) {
	if _, err := NewClient(Config{}); err == nil {
		t.Error("empty config must fail")
	}
}
