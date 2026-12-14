// Package account is the Exness Account API client: desired leverage,
// execution type and trial-account deposits.
//
// Requests go directly to the host shown by the DNS widget in Key Management
// (not to a trading Access Point).
package account

import (
	"context"
	"net/url"

	exness "github.com/doko89/exness-go"
)

// Client is an Account API client.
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

func (c *Client) patch(ctx context.Context, path string, req any, opts ...exness.Option) (*EmptyObjectResponse, error) {
	var out EmptyObjectResponse
	if err := c.c.Do(ctx, exness.Request{Method: "PATCH", Path: path, Body: req}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

func accountsPath(accountID, suffix string) string {
	return "/v1/accounts/" + url.PathEscape(accountID) + suffix
}

// PatchAccountLeverageDesired sets the desired leverage of a trading account.
func (c *Client) PatchAccountLeverageDesired(ctx context.Context, accountID string, req LeverageDesiredRequest, opts ...exness.Option) (*EmptyObjectResponse, error) {
	return c.patch(ctx, accountsPath(accountID, "/leverage_desired"), req, opts...)
}

// PatchAccountExecutionType sets the execution type (Pro accounts only).
func (c *Client) PatchAccountExecutionType(ctx context.Context, accountID string, req ExecutionTypeRequest, opts ...exness.Option) (*EmptyObjectResponse, error) {
	return c.patch(ctx, accountsPath(accountID, "/execution_type"), req, opts...)
}

// DepositTrialAccount deposits to a trial (demo) account; accepted for
// asynchronous processing and answered with an empty object.
func (c *Client) DepositTrialAccount(ctx context.Context, accountID string, req TrialDepositRequest, opts ...exness.Option) (*EmptyObjectResponse, error) {
	var out EmptyObjectResponse
	path := accountsPath(accountID, "/deposit")
	if err := c.c.Do(ctx, exness.Request{Method: "POST", Path: path, Body: req}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
