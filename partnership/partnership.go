// Package partnership is the Exness Partner API client: campaigns and links,
// partner tiers, referral-agent links, autorebates, EXD wallet/transfers and
// reports.
//
// Partnership signing differs from the other APIs: the idempotency_key in the
// signed payload is always empty and no EXN-IDEMPOTENCY-KEY header is sent.
// Writes are therefore not retried automatically by the core client; after an
// unknown write outcome, read the resource state before retrying. EXD client
// transfers carry an operation_uid body field for retry identification.
package partnership

import (
	"net/url"
	"strconv"

	exness "github.com/doko89/exness-go"
)

// Client is a Partner API client.
type Client struct{ c *exness.Client }

// New returns a Client using the given core client. BaseURL must be the
// Partnership API host from the partner credentials.
func New(c *exness.Client) *Client { return &Client{c: c} }

// NewClient builds a Client from a core config.
func NewClient(cfg exness.Config) (*Client, error) {
	c, err := exness.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{c: c}, nil
}

// WithBaseURL returns a Client talking to a different Partnership host.
func (c *Client) WithBaseURL(baseURL string) *Client {
	return &Client{c: c.c.WithBaseURL(baseURL)}
}

// Raw returns the underlying core client.
func (c *Client) Raw() *exness.Client { return c.c }

// Query helpers used by the generated methods. Slices repeat the parameter
// (the API rejects duplicate scalar parameters but accepts repeated array
// parameters).
func addQueryString(q url.Values, name, v string) { q.Set(name, v) }

func addQueryInt64(q url.Values, name string, v int64) {
	q.Set(name, strconv.FormatInt(v, 10))
}

func addQueryFloat64(q url.Values, name string, v float64) {
	q.Set(name, strconv.FormatFloat(v, 'f', -1, 64))
}

func addQueryBool(q url.Values, name string, v bool) {
	q.Set(name, strconv.FormatBool(v))
}

func addQueryStringSlice(q url.Values, name string, vs []string) {
	for _, v := range vs {
		q[name] = append(q[name], v)
	}
}

func addQueryInt64Slice(q url.Values, name string, vs []int64) {
	for _, v := range vs {
		q[name] = append(q[name], strconv.FormatInt(v, 10))
	}
}

func addQueryFloat64Slice(q url.Values, name string, vs []float64) {
	for _, v := range vs {
		q[name] = append(q[name], strconv.FormatFloat(v, 'f', -1, 64))
	}
}
