// Package hostdiscovery is the Exness Host Discovery API client. It resolves
// the trading Access Point of an account; requests go to the host shown by
// the DNS widget in Key Management, never to an Access Point.
package hostdiscovery

import (
	"context"
	"net/url"

	exness "github.com/doko89/exness-go"
)

// Client is a Host Discovery API client.
type Client struct{ c *exness.Client }

// New returns a Client using the given core client.
func New(c *exness.Client) *Client { return &Client{c: c} }

// NewClient builds a Client from a core config.
func NewClient(cfg exness.Config) (*Client, error) {
	c, err := exness.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{c: c}, nil
}

// WithBaseURL returns a Client talking to a different host.
func (c *Client) WithBaseURL(baseURL string) *Client {
	return &Client{c: c.c.WithBaseURL(baseURL)}
}

// Raw returns the underlying core client.
func (c *Client) Raw() *exness.Client { return c.c }

// GetTradingAccessPoint resolves the trading Access Point of an account.
func (c *Client) GetTradingAccessPoint(ctx context.Context, accountID string) (*AccessPointResponse, error) {
	q := url.Values{}
	q.Set("account_id", accountID)
	var out AccessPointResponse
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/trading/access-point", Query: q}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
