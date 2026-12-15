package exness

import (
	"crypto/ed25519"
	"net/http"
	"testing"
	"time"
)

func TestRetryAfterDelayFormats(t *testing.T) {
	future := time.Now().Add(90 * time.Second).UTC()
	cases := []struct {
		name     string
		value    string
		min, max time.Duration
	}{
		{"delta seconds", "7", 7 * time.Second, 7 * time.Second},
		{"RFC 3339 body field", future.Format(time.RFC3339), 80 * time.Second, 91 * time.Second},
		{"HTTP date", future.Format(http.TimeFormat), 80 * time.Second, 91 * time.Second},
		{"past RFC 3339", "2001-01-01T00:00:00Z", 0, 0},
		{"garbage", "soon", 0, 0},
		{"absent", "", 0, 0},
	}
	for _, tc := range cases {
		got := (&APIError{RetryAfter: tc.value}).RetryAfterDelay()
		if got < tc.min || got > tc.max {
			t.Errorf("%s: RetryAfterDelay(%q) = %v, want [%v, %v]", tc.name, tc.value, got, tc.min, tc.max)
		}
	}
}

func TestParseAPIErrorRetryAfterFromBody(t *testing.T) {
	num := parseAPIError(429, []byte(`{"code":1003,"error_message":"AUTH_RATE_LIMIT","retry_after":"2026-03-16T12:54:40Z"}`), "")
	if num.RetryAfter != "2026-03-16T12:54:40Z" {
		t.Errorf("numeric envelope RetryAfter = %q", num.RetryAfter)
	}
	str := parseAPIError(429, []byte(`{"code":"Throttled","message":"slow down","retry_after":"2026-09-22T12:00:00Z"}`), "")
	if str.CodeString != "Throttled" || str.RetryAfter != "2026-09-22T12:00:00Z" {
		t.Errorf("string envelope = %+v", str)
	}
	hdr := parseAPIError(429, []byte(`{"code":"Throttled","retry_after":"2026-09-22T12:00:00Z"}`), "3")
	if hdr.RetryAfter != "3" {
		t.Errorf("Retry-After header must win over the body field, got %q", hdr.RetryAfter)
	}
}

func TestParsePrivateKeyRejectsMismatchedPublicHalf(t *testing.T) {
	_, priv := newTestKey()
	if _, err := ed25519KeyFromBytes(priv); err != nil {
		t.Fatalf("valid 64-byte key rejected: %v", err)
	}
	bad := append(ed25519.PrivateKey(nil), priv...)
	bad[ed25519.PrivateKeySize-1] ^= 0xFF
	if _, err := ed25519KeyFromBytes(bad); err == nil {
		t.Fatal("64-byte key with a corrupted public half must be rejected")
	}
}
