package exness

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// UserAgent identifies this library on every request.
const UserAgent = "exness-go/0.1.0"

const defaultTimeout = 30 * time.Second

// Config configures a Client.
//
//	BaseURL is the API host: the trading Access Point for the Trader API, the
//	host from the DNS widget for Accounts/Host Discovery, the Partnership API
//	host for the Partner API, and the onboarding host for Payments. Sub-package
//	clients can override it per service (see WithBaseURL).
type Config struct {
	APIKey     string
	PrivateKey ed25519.PrivateKey // see ParsePrivateKey
	BaseURL    string

	// HTTPClient defaults to a client with a 30s timeout.
	HTTPClient *http.Client
	UserAgent  string

	// MaxRetries is the number of retries after the first attempt for safe
	// requests. 0 means the default (3); a negative value disables retries.
	MaxRetries int

	// Now supplies timestamps for signing; defaults to time.Now.
	Now func() time.Time
}

// Client is a signed HTTP client for the Exness APIs. The zero value is not
// usable; construct it with NewClient.
type Client struct {
	apiKey     string
	privateKey ed25519.PrivateKey
	baseURL    string
	httpClient *http.Client
	userAgent  string
	maxRetries int
	retryBase  time.Duration
	now        func() time.Time
}

// NewClient validates the config and returns a Client.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("exness: APIKey is required")
	}
	if len(cfg.PrivateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("exness: PrivateKey must be %d bytes (see ParsePrivateKey)", ed25519.PrivateKeySize)
	}
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, errors.New("exness: BaseURL is required")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: defaultTimeout}
	}
	ua := cfg.UserAgent
	if ua == "" {
		ua = UserAgent
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	retries := cfg.MaxRetries
	switch {
	case retries == 0:
		retries = 3
	case retries < 0:
		retries = 0
	}
	return &Client{
		apiKey:     cfg.APIKey,
		privateKey: cfg.PrivateKey,
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		httpClient: hc,
		userAgent:  ua,
		maxRetries: retries,
		retryBase:  200 * time.Millisecond,
		now:        now,
	}, nil
}

// WithBaseURL returns a shallow copy of the client that talks to a different
// host (same credentials). Use it when one API key serves several hosts, e.g.
// Host Discovery versus the trading Access Point.
func (c *Client) WithBaseURL(baseURL string) *Client {
	clone := *c
	clone.baseURL = strings.TrimRight(baseURL, "/")
	return &clone
}

func (c *Client) nowFn() time.Time { return c.now() }

// BaseURL returns the host this client talks to.
func (c *Client) BaseURL() string { return c.baseURL }

// UserAgent returns the User-Agent header sent on every request.
func (c *Client) UserAgent() string { return c.userAgent }

// NewIdempotencyKey returns a random UUID-shaped idempotency key.
func NewIdempotencyKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Request is one signed API call.
//
// Exactly one of Body and BodyRaw may be set. Body is JSON-marshaled; BodyRaw
// is sent as-is (and hashed as-is). Path must start with "/" and carry no
// query string: pass filters in Query so the signed path is the encoded path
// actually sent.
type Request struct {
	Method  string
	Path    string
	Query   url.Values
	Body    any
	BodyRaw []byte

	// IdempotencyKey is sent as EXN-IDEMPOTENCY-KEY (Trading, Accounts,
	// Payments, Host Discovery). Leave empty to auto-generate one for
	// non-GET requests. Ignored for Partnership requests, whose signed
	// payload always carries an empty idempotency_key.
	IdempotencyKey string

	// Partnership selects Partner API signing rules. Writes in this mode are
	// never retried automatically (except idempotent-by-body transfers the
	// caller retries itself after reading state).
	Partnership bool
}

// Option mutates a Request before it is sent.
type Option func(*Request)

// WithIdempotencyKey pins the idempotency key of a write request, so a caller
// retry replays the same key instead of creating a second operation.
func WithIdempotencyKey(key string) Option {
	return func(r *Request) { r.IdempotencyKey = key }
}

// Do sends one signed request, retrying safe failures with exponential
// backoff (honouring Retry-After). A request is safe to retry when it is a
// GET or carries an idempotency key; Partnership writes are never retried.
//
// On a 2xx response the body is decoded into out (out may be nil). On failure
// the error is *APIError for HTTP responses, or wraps the transport error.
func (c *Client) Do(ctx context.Context, req Request, out any, opts ...Option) error {
	for _, opt := range opts {
		opt(&req)
	}
	if req.Body != nil && req.BodyRaw != nil {
		return errors.New("exness: Request.Body and Request.BodyRaw are mutually exclusive")
	}
	if !strings.HasPrefix(req.Path, "/") {
		return fmt.Errorf("exness: Request.Path must start with /, got %q", req.Path)
	}
	method := strings.ToUpper(req.Method)
	if method == "" {
		return errors.New("exness: Request.Method is required")
	}

	var bodyBytes []byte
	switch {
	case req.BodyRaw != nil:
		bodyBytes = req.BodyRaw
	case req.Body != nil:
		b, err := json.Marshal(req.Body)
		if err != nil {
			return fmt.Errorf("exness: marshal request body: %w", err)
		}
		bodyBytes = b
	}

	idempotencyKey := req.IdempotencyKey
	if !req.Partnership && method != http.MethodGet && idempotencyKey == "" {
		idempotencyKey = NewIdempotencyKey()
	}

	rawURL := c.baseURL + req.Path
	if len(req.Query) > 0 {
		rawURL += "?" + req.Query.Encode()
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("exness: parse URL: %w", err)
	}
	pathWithQuery := parsed.RequestURI()

	safe := method == http.MethodGet || method == http.MethodHead ||
		(idempotencyKey != "" && !req.Partnership)
	maxAttempts := 1
	if safe {
		maxAttempts += c.maxRetries
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			delay := c.retryDelay(lastErr, attempt)
			if err := sleepContext(ctx, delay); err != nil {
				return err
			}
		}
		lastErr = c.doOnce(ctx, method, parsed.String(), pathWithQuery, bodyBytes, idempotencyKey, req.Partnership, out)
		if lastErr == nil {
			return nil
		}
		if ctx.Err() != nil {
			return lastErr
		}
		if attempt == maxAttempts-1 || !isRetryable(lastErr) {
			return lastErr
		}
	}
	return lastErr
}

func (c *Client) doOnce(ctx context.Context, method, rawURL, pathWithQuery string, body []byte, idempotencyKey string, partnership bool, out any) error {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return fmt.Errorf("exness: build request: %w", err)
	}
	for name, value := range c.sign(method, pathWithQuery, body, idempotencyKey, partnership, c.nowFn()) {
		req.Header.Set(name, value)
	}
	req.Header.Set("User-Agent", c.userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &transportError{err: err}
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return &transportError{err: err}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, respBody, resp.Header.Get("Retry-After"))
	}
	if out != nil && len(bytes.TrimSpace(respBody)) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("exness: decode response: %w", err)
		}
	}
	return nil
}

// transportError marks a non-HTTP failure (dial, timeout, reset). Such
// failures are retryable for safe requests.
type transportError struct{ err error }

func (e *transportError) Error() string { return "exness: " + e.err.Error() }
func (e *transportError) Unwrap() error { return e.err }

func isRetryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Retryable()
	}
	var transErr *transportError
	return errors.As(err, &transErr)
}

func (c *Client) retryDelay(lastErr error, attempt int) time.Duration {
	var apiErr *APIError
	if errors.As(lastErr, &apiErr) {
		if d := apiErr.RetryAfterDelay(); d > 0 {
			return d
		}
	}
	delay := c.retryBase << (attempt - 1)
	if delay > 5*time.Second || delay < 0 {
		delay = 5 * time.Second
	}
	return delay
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
