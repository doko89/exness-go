package exness

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SignVersion is the only supported EXN-SIGN-VERSION value.
const SignVersion = 1

var b64urlNoPad = base64.RawURLEncoding

// signedPayload is the JSON object carried (base64url-encoded) in EXN-DATA.
// Field order is fixed by the struct definition.
type signedPayload struct {
	APIKey         string `json:"api_key"`
	IdempotencyKey string `json:"idempotency_key"`
	Timestamp      int64  `json:"timestamp"`
	SignVersion    int    `json:"sign_version"`
	Method         string `json:"method"`
	Path           string `json:"path"`
	BodyHash       string `json:"body_hash"`
}

// sign builds the EXN-* headers for one request.
//
// EXN-SIGN is the Ed25519 signature over the decoded payload bytes (not over
// the base64url text). pathWithQuery must be exactly the path and query string
// sent on the wire: the server rejects reordered or re-encoded queries.
//
// partnership selects the Partnership variant: the idempotency_key payload
// field is always "" and no EXN-IDEMPOTENCY-KEY header is sent (the Partner
// API defines no such security scheme). For the other APIs the header mirrors
// the payload value ("" for GET requests).
func (c *Client) sign(method, pathWithQuery string, body []byte, idempotencyKey string, partnership bool, ts time.Time) map[string]string {
	if partnership {
		idempotencyKey = ""
	}
	bodyHash := sha256.Sum256(body)
	payload := signedPayload{
		APIKey:         c.apiKey,
		IdempotencyKey: idempotencyKey,
		Timestamp:      ts.UnixMilli(),
		SignVersion:    SignVersion,
		Method:         method,
		Path:           pathWithQuery,
		BodyHash:       b64urlNoPad.EncodeToString(bodyHash[:]),
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		panic(err) // payload contains only plain strings/ints; cannot fail
	}
	signature := ed25519.Sign(c.privateKey, payloadBytes)
	headers := map[string]string{
		"EXN-API-KEY":      c.apiKey,
		"EXN-TIMESTAMP":    fmt.Sprintf("%d", payload.Timestamp),
		"EXN-SIGN-VERSION": fmt.Sprintf("%d", SignVersion),
		"EXN-DATA":         b64urlNoPad.EncodeToString(payloadBytes),
		"EXN-SIGN":         b64urlNoPad.EncodeToString(signature),
	}
	if !partnership {
		headers["EXN-IDEMPOTENCY-KEY"] = idempotencyKey
	}
	return headers
}

// SignedHeaders returns the EXN-* signing headers for a non-Partnership
// request. It is exported for transports the built-in client does not cover
// (for example the WebSocket handshake in the trading package).
func (c *Client) SignedHeaders(method, pathWithQuery string, body []byte, idempotencyKey string) map[string]string {
	return c.sign(method, pathWithQuery, body, idempotencyKey, false, c.now())
}

// ParsePrivateKey parses an Ed25519 private key in any of the forms Exness
// key management hands out:
//
//   - PEM PKCS#8 ("-----BEGIN PRIVATE KEY-----")
//   - base64url / base64 / std encoding of a 32-byte seed or 64-byte key
//   - hex encoding of a 32-byte seed or 64-byte key
//   - the raw 32/64 bytes themselves
func ParsePrivateKey(data []byte) (ed25519.PrivateKey, error) {
	trimmed := strings.TrimSpace(string(data))
	if block, _ := pem.Decode(data); block != nil {
		k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("exness: parse PEM private key: %w", err)
		}
		key, ok := k.(ed25519.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("exness: PEM key is %T, want ed25519.PrivateKey", k)
		}
		return key, nil
	}
	for _, enc := range []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding, base64.StdEncoding, base64.RawStdEncoding} {
		if raw, err := enc.DecodeString(trimmed); err == nil {
			if key, err := ed25519KeyFromBytes(raw); err == nil {
				return key, nil
			}
		}
	}
	if raw, err := hex.DecodeString(trimmed); err == nil {
		if key, err := ed25519KeyFromBytes(raw); err == nil {
			return key, nil
		}
	}
	return ed25519KeyFromBytes(data)
}

func ed25519KeyFromBytes(raw []byte) (ed25519.PrivateKey, error) {
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		key := ed25519.NewKeyFromSeed(raw[:ed25519.SeedSize])
		if !bytes.Equal(key[ed25519.SeedSize:], raw[ed25519.SeedSize:]) {
			return nil, errors.New("exness: Ed25519 key: public half does not match the seed")
		}
		return key, nil
	default:
		return nil, fmt.Errorf("exness: Ed25519 key must be %d-byte seed or %d-byte key, got %d bytes",
			ed25519.SeedSize, ed25519.PrivateKeySize, len(raw))
	}
}
