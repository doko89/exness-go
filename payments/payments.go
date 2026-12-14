// Package payments is the Exness Payments API client: account-to-account
// transfers with idempotency-key replay protection. The host follows the
// Payments credentials given at onboarding.
package payments

import (
	"context"
	"net/url"

	exness "github.com/doko89/exness-go"
)

// Client is a Payments API client.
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

// CreateTransfer creates a transfer. Creation does not mean the money has
// moved; poll GetTransfer for the final status. Retrying with the same
// idempotency key returns the original transfer_id.
func (c *Client) CreateTransfer(ctx context.Context, req TransferRequest, opts ...exness.Option) (*TransferCreated, error) {
	var out TransferCreated
	if err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/transfers", Body: req}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAccountBalance returns the transferable balance of an account.
func (c *Client) GetAccountBalance(ctx context.Context, accountID string) (*AccountBalance, error) {
	var out AccountBalance
	path := "/v1/accounts/" + url.PathEscape(accountID) + "/balance"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTransfer returns the current status of a transfer.
func (c *Client) GetTransfer(ctx context.Context, transferID string) (*Transfer, error) {
	var out Transfer
	path := "/v1/transfers/" + url.PathEscape(transferID)
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
