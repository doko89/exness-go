// Package trading is the Exness Trader API client: market data, pending
// orders, positions, operation status, history, configuration and the
// WebSocket server-events/ticks streams (see websocket.go).
//
// Trading writes are asynchronous: they return an AckResponse (202) and the
// final result arrives through transaction events or is polled with
// GetOperationStatus. Every write carries an idempotency key (auto-generated
// unless pinned with exness.WithIdempotencyKey) so retries are safe.
package trading

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	exness "github.com/doko89/exness-go"
)

// Client is a Trader API client bound to one credited exness.Client.
type Client struct{ c *exness.Client }

// New returns a Client using the given core client (and its BaseURL, normally
// the account Access Point obtained from Host Discovery).
func New(c *exness.Client) *Client { return &Client{c: c} }

// NewClient builds a Client from a core config.
func NewClient(cfg exness.Config) (*Client, error) {
	c, err := exness.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{c: c}, nil
}

// WithBaseURL returns a Client talking to a different Access Point.
func (c *Client) WithBaseURL(baseURL string) *Client {
	return &Client{c: c.c.WithBaseURL(baseURL)}
}

// Raw returns the underlying core client.
func (c *Client) Raw() *exness.Client { return c.c }

func accountPath(accountID, suffix string) string {
	return "/v1/trading/accounts/" + url.PathEscape(accountID) + suffix
}

// ---- Market data ----

// CandleHistoryParams are the query parameters of GetCandleHistory.
type CandleHistoryParams struct {
	Instrument string // required
	PriceType  string // "bid" (default), "ask" or "both"
	Timeframe  string // required: S1,S5,S15,M1,M3,M5,M10,M15,M30,H1,H2,H4,D1,W1,MN
	From       time.Time
	To         *time.Time // exclusive; omit when Count is set
	Count      *int       // bidirectional, non-zero; omit when To is set
}

// GetCandleHistory returns historical candles. From is inclusive, To is
// exclusive. Use either From+Count or From+To, within the limits reported by
// GetLimits.
func (c *Client) GetCandleHistory(ctx context.Context, accountID string, params CandleHistoryParams) (*CandleHistoryResponse, error) {
	if params.Instrument == "" || params.Timeframe == "" || params.From.IsZero() {
		return nil, errors.New("trading: Instrument, Timeframe and From are required")
	}
	if params.To != nil && params.Count != nil {
		return nil, errors.New("trading: To and Count are mutually exclusive")
	}
	if params.Count != nil && *params.Count == 0 {
		return nil, errors.New("trading: Count must be non-zero")
	}
	q := url.Values{}
	q.Set("instrument", params.Instrument)
	q.Set("timeframe", params.Timeframe)
	q.Set("from", formatTime(params.From))
	if params.PriceType != "" {
		q.Set("price_type", params.PriceType)
	}
	if params.To != nil {
		q.Set("to", formatTime(*params.To))
	}
	if params.Count != nil {
		q.Set("count", fmt.Sprint(*params.Count))
	}
	var out CandleHistoryResponse
	err := c.c.Do(ctx, exness.Request{
		Method: "GET",
		Path:   "/v1/market-data/accounts/" + url.PathEscape(accountID) + "/candles",
		Query:  q,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z07:00")
}

// ---- Orders and positions ----

// NewPendingOrderRequest is the union of the limit, stop and SLTP pending
// order requests. Fields irrelevant to the chosen Type are omitted. Prefer
// the typed PlaceLimitOrder/PlaceStopOrder/PlaceSltpOrder constructors
// and their typed request structs when the type is known statically.
type NewPendingOrderRequest struct {
	Instrument      *InstrumentName         `json:"instrument,omitempty"`
	Side            *string                 `json:"side,omitempty"`
	Type            string                  `json:"type"`
	Volume          *InstrumentVolumeString `json:"volume,omitempty"`
	Price           *InstrumentPriceString  `json:"price,omitempty"`
	StopLossPrice   *InstrumentPriceString  `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *InstrumentPriceString  `json:"take_profit_price,omitempty"`
	Comment         *string                 `json:"comment,omitempty"`
	PositionID      *UInt64String           `json:"position_id,omitempty"`
}

// PlacePendingOrder places a limit, stop or SLTP pending order from the
// merged request struct. Prefer PlaceLimitOrder, PlaceStopOrder or
// PlaceSltpOrder when the order type is known statically.
func (c *Client) PlacePendingOrder(ctx context.Context, accountID string, req NewPendingOrderRequest, opts ...exness.Option) (*AckResponse, error) {
	var out AckResponse
	if err := c.c.Do(ctx, exness.Request{Method: "POST", Path: accountPath(accountID, "/orders"), Body: req}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// PlaceLimitOrder places a limit pending order.
func (c *Client) PlaceLimitOrder(ctx context.Context, accountID string, req NewLimitOrderRequest, opts ...exness.Option) (*AckResponse, error) {
	return c.PlacePendingOrder(ctx, accountID, pendingOrderFromLimit(req), opts...)
}

// PlaceStopOrder places a stop pending order.
func (c *Client) PlaceStopOrder(ctx context.Context, accountID string, req NewStopOrderRequest, opts ...exness.Option) (*AckResponse, error) {
	return c.PlacePendingOrder(ctx, accountID, pendingOrderFromStop(req), opts...)
}

// PlaceSltpOrder places an SLTP order on an open position.
func (c *Client) PlaceSltpOrder(ctx context.Context, accountID string, req NewSltpOrderRequest, opts ...exness.Option) (*AckResponse, error) {
	return c.PlacePendingOrder(ctx, accountID, pendingOrderFromSltp(req), opts...)
}

func pendingOrderFromLimit(r NewLimitOrderRequest) NewPendingOrderRequest {
	return NewPendingOrderRequest{
		Instrument: &r.Instrument, Side: &r.Side, Type: r.Type, Volume: &r.Volume,
		Price: &r.Price, StopLossPrice: r.StopLossPrice, TakeProfitPrice: r.TakeProfitPrice, Comment: r.Comment,
	}
}
func pendingOrderFromStop(r NewStopOrderRequest) NewPendingOrderRequest {
	return NewPendingOrderRequest{
		Instrument: &r.Instrument, Side: &r.Side, Type: r.Type, Volume: &r.Volume,
		Price: &r.Price, StopLossPrice: r.StopLossPrice, TakeProfitPrice: r.TakeProfitPrice, Comment: r.Comment,
	}
}
func pendingOrderFromSltp(r NewSltpOrderRequest) NewPendingOrderRequest {
	return NewPendingOrderRequest{
		PositionID: &r.PositionID, Type: r.Type,
		StopLossPrice: r.StopLossPrice, TakeProfitPrice: r.TakeProfitPrice, Comment: r.Comment,
	}
}

// OptionalPrice is a modify-order SL/TP value with three states: unset
// (field omitted, value unchanged), set to a price, or null (remove SL/TP).
// Use PriceValue and PriceNull to construct one.
type OptionalPrice struct {
	null  bool
	value string
}

// PriceValue sets a new stop-loss/take-profit price.
func PriceValue(v string) *OptionalPrice { return &OptionalPrice{value: v} }

// PriceNull removes the stop-loss/take-profit (sent as JSON null).
func PriceNull() *OptionalPrice { return &OptionalPrice{null: true} }

func (o OptionalPrice) MarshalJSON() ([]byte, error) {
	if o.null {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}

// ModifyOrderRequest modifies an active pending or SLTP order. At least one
// of Price, StopLossPrice, TakeProfitPrice must be set. Comment is a pointer
// so that an empty comment can be sent explicitly to clear it.
type ModifyOrderRequest struct {
	Price           *InstrumentPriceString `json:"price,omitempty"`
	StopLossPrice   *OptionalPrice         `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *OptionalPrice         `json:"take_profit_price,omitempty"`
	Comment         *string                `json:"comment,omitempty"`
}

// ModifyOrder modifies an active pending or SLTP order.
func (c *Client) ModifyOrder(ctx context.Context, accountID, orderID string, req ModifyOrderRequest, opts ...exness.Option) (*AckResponse, error) {
	var out AckResponse
	path := "/v1/trading/accounts/" + url.PathEscape(accountID) + "/orders/" + url.PathEscape(orderID)
	if err := c.c.Do(ctx, exness.Request{Method: "PATCH", Path: path, Body: req}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelPendingOrder cancels a pending or SLTP order.
func (c *Client) CancelPendingOrder(ctx context.Context, accountID, orderID string, opts ...exness.Option) (*AckResponse, error) {
	var out AckResponse
	path := "/v1/trading/accounts/" + url.PathEscape(accountID) + "/orders/" + url.PathEscape(orderID)
	if err := c.c.Do(ctx, exness.Request{Method: "DELETE", Path: path}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// OpenPosition opens a position with immediate market execution.
func (c *Client) OpenPosition(ctx context.Context, accountID string, req OpenPositionRequest, opts ...exness.Option) (*AckResponse, error) {
	var out AckResponse
	if err := c.c.Do(ctx, exness.Request{Method: "POST", Path: accountPath(accountID, "/positions"), Body: req}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ClosePositionParams are the query parameters of ClosePosition.
type ClosePositionParams struct {
	Volume            *ClosePositionVolumeString // omit for a full close
	Price             *InstrumentPriceString
	Deviation         *DeviationString
	CloseByPositionID *UInt64String
}

// ClosePosition closes a position in full (no Volume) or partially.
func (c *Client) ClosePosition(ctx context.Context, accountID, positionID string, params ClosePositionParams, opts ...exness.Option) (*AckResponse, error) {
	q := url.Values{}
	if params.Volume != nil {
		q.Set("volume", string(*params.Volume))
	}
	if params.Price != nil {
		q.Set("price", string(*params.Price))
	}
	if params.Deviation != nil {
		q.Set("deviation", string(*params.Deviation))
	}
	if params.CloseByPositionID != nil {
		q.Set("close_by_position_id", string(*params.CloseByPositionID))
	}
	var out AckResponse
	path := "/v1/trading/accounts/" + url.PathEscape(accountID) + "/positions/" + url.PathEscape(positionID)
	if err := c.c.Do(ctx, exness.Request{Method: "DELETE", Path: path, Query: q}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- State, operations, history ----

// GetTradingStateSnapshot returns open orders, open positions and account state.
func (c *Client) GetTradingStateSnapshot(ctx context.Context, accountID string) (*TradingStateSnapshot, error) {
	var out TradingStateSnapshot
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: accountPath(accountID, "/snapshot")}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetOperationStatus polls an asynchronous trading operation (retained 24h).
func (c *Client) GetOperationStatus(ctx context.Context, accountID, operationID string) (*OperationStatusResponse, error) {
	var out OperationStatusResponse
	path := "/v1/trading/accounts/" + url.PathEscape(accountID) + "/operations/" + url.PathEscape(operationID)
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersHistoryParams are the query parameters of GetOrdersHistory. Use
// either From (required without Cursor) or Cursor; Cursor accepts only Limit
// alongside it.
type OrdersHistoryParams struct {
	From       *time.Time
	To         *time.Time
	Cursor     string
	Limit      *int
	OrderState string // filled, cancelled, rejected
	Instrument string
}

// GetOrdersHistory returns historical closed orders, oldest first.
func (c *Client) GetOrdersHistory(ctx context.Context, accountID string, params OrdersHistoryParams) (*OrdersHistoryResponse, error) {
	q := historyQuery(params.From, params.To, params.Cursor, params.Limit)
	if params.OrderState != "" {
		q.Set("order_state", params.OrderState)
	}
	if params.Instrument != "" {
		q.Set("instrument", params.Instrument)
	}
	var out OrdersHistoryResponse
	path := "/v1/history/accounts/" + url.PathEscape(accountID) + "/orders"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path, Query: q}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DealsHistoryParams are the query parameters of GetDealsHistory.
type DealsHistoryParams struct {
	From       *time.Time
	To         *time.Time
	Cursor     string
	Limit      *int
	DealType   string // open, close, balance, null_compensation, admin_fee, swap_fee, dividend, exness_dollar
	Instrument string
}

// GetDealsHistory returns historical deals, oldest first.
func (c *Client) GetDealsHistory(ctx context.Context, accountID string, params DealsHistoryParams) (*DealsHistoryResponse, error) {
	q := historyQuery(params.From, params.To, params.Cursor, params.Limit)
	if params.DealType != "" {
		q.Set("deal_type", params.DealType)
	}
	if params.Instrument != "" {
		q.Set("instrument", params.Instrument)
	}
	var out DealsHistoryResponse
	path := "/v1/history/accounts/" + url.PathEscape(accountID) + "/deals"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path, Query: q}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func historyQuery(from, to *time.Time, cursor string, limit *int) url.Values {
	q := url.Values{}
	if from != nil {
		q.Set("from", formatTime(*from))
	}
	if to != nil {
		q.Set("to", formatTime(*to))
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if limit != nil {
		q.Set("limit", fmt.Sprint(*limit))
	}
	return q
}

// ---- Configuration ----

// GetAccountDetails returns account info and settings.
func (c *Client) GetAccountDetails(ctx context.Context, accountID string) (*AccountDetailsResponse, error) {
	var out AccountDetailsResponse
	path := "/v1/configuration/accounts/" + url.PathEscape(accountID) + "/account"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAvailableInstrumentList lists the instruments available for the account.
func (c *Client) GetAvailableInstrumentList(ctx context.Context, accountID string, tradableOnly bool) (*InstrumentNameListResponse, error) {
	q := url.Values{}
	if tradableOnly {
		q.Set("tradable_only", "true")
	}
	var out InstrumentNameListResponse
	path := "/v1/configuration/accounts/" + url.PathEscape(accountID) + "/instruments"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path, Query: q}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetInstrumentCondition returns the trading contract (conditions) of one instrument.
func (c *Client) GetInstrumentCondition(ctx context.Context, accountID, instrument string) (*InstrumentConditionResponse, error) {
	var out InstrumentConditionResponse
	path := "/v1/configuration/accounts/" + url.PathEscape(accountID) + "/instruments/" + url.PathEscape(instrument) + "/conditions"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLimits returns the effective REST and WebSocket limits for the account.
func (c *Client) GetLimits(ctx context.Context, accountID string) (*LimitsResponse, error) {
	var out LimitsResponse
	path := "/v1/configuration/accounts/" + url.PathEscape(accountID) + "/limits"
	if err := c.c.Do(ctx, exness.Request{Method: "GET", Path: path}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
