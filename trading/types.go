// Code generated from docs/openapi/trading.public.yaml (Exness Trader API v1.0.2). DO NOT EDIT.
// Regenerate by re-running the generator against the OpenAPI file.

package trading

import (
	"time"
)

type PublicApiErrorCode int

const (
	PublicApiErrorCodeSystemRateLimit                   PublicApiErrorCode = 1
	PublicApiErrorCodeSystemTemporaryUnavailable        PublicApiErrorCode = 2
	PublicApiErrorCodeSystemInternalError               PublicApiErrorCode = 3
	PublicApiErrorCodeAuthInvalidAPIKey                 PublicApiErrorCode = 1000
	PublicApiErrorCodeAuthInvalidSignature              PublicApiErrorCode = 1001
	PublicApiErrorCodeAuthPermissionDenied              PublicApiErrorCode = 1002
	PublicApiErrorCodeAccountNotFound                   PublicApiErrorCode = 2000
	PublicApiErrorCodeAccountDisabled                   PublicApiErrorCode = 2001
	PublicApiErrorCodeAccountCloseOnly                  PublicApiErrorCode = 2002
	PublicApiErrorCodeRequestInvalid                    PublicApiErrorCode = 3000
	PublicApiErrorCodeRequestInvalidParameters          PublicApiErrorCode = 3001
	PublicApiErrorCodeRequestInvalidPrice               PublicApiErrorCode = 3002
	PublicApiErrorCodeRequestInvalidTimeframe           PublicApiErrorCode = 3003
	PublicApiErrorCodeRequestInvalidTimeRange           PublicApiErrorCode = 3004
	PublicApiErrorCodeRequestInvalidCount               PublicApiErrorCode = 3005
	PublicApiErrorCodeRequestInvalidLimit               PublicApiErrorCode = 3006
	PublicApiErrorCodeRequestInvalidCursor              PublicApiErrorCode = 3007
	PublicApiErrorCodeRequestInvalidPriceType           PublicApiErrorCode = 3008
	PublicApiErrorCodeRequestInvalidFilterCombination   PublicApiErrorCode = 3009
	PublicApiErrorCodeRequestUnsupportedMediaType       PublicApiErrorCode = 3010
	PublicApiErrorCodeRequestMethodNotAllowed           PublicApiErrorCode = 3011
	PublicApiErrorCodeRequestOrderNotFound              PublicApiErrorCode = 3012
	PublicApiErrorCodeRequestPositionNotFound           PublicApiErrorCode = 3013
	PublicApiErrorCodeRequestOperationNotFound          PublicApiErrorCode = 3014
	PublicApiErrorCodeRequestRateLimit                  PublicApiErrorCode = 3015
	PublicApiErrorCodeMarketInstrumentNotFound          PublicApiErrorCode = 4000
	PublicApiErrorCodeMarketTradeDisabled               PublicApiErrorCode = 4001
	PublicApiErrorCodeMarketCloseOnly                   PublicApiErrorCode = 4002
	PublicApiErrorCodeMarketSessionClosed               PublicApiErrorCode = 4003
	PublicApiErrorCodeMarketNoQuotes                    PublicApiErrorCode = 4004
	PublicApiErrorCodeTradingRuleInvalidVolume          PublicApiErrorCode = 5000
	PublicApiErrorCodeTradingRuleVolumeTooSmall         PublicApiErrorCode = 5001
	PublicApiErrorCodeTradingRuleVolumeTooLarge         PublicApiErrorCode = 5002
	PublicApiErrorCodeTradingRuleInvalidVolumeStep      PublicApiErrorCode = 5003
	PublicApiErrorCodeTradingRuleInvalidRemainingVolume PublicApiErrorCode = 5004
	PublicApiErrorCodeTradingRuleInvalidPriceLevels     PublicApiErrorCode = 5005
	PublicApiErrorCodeTradingRuleInsufficientMargin     PublicApiErrorCode = 5006
	PublicApiErrorCodeTradingRuleMarginLevelTooLow      PublicApiErrorCode = 5007
	PublicApiErrorCodeTradingRuleOperationRestricted    PublicApiErrorCode = 5008
	PublicApiErrorCodeTradingRuleTooManyPendingOrders   PublicApiErrorCode = 5009
	PublicApiErrorCodeTradingRuleTooManyOpenPositions   PublicApiErrorCode = 5010
	PublicApiErrorCodeExecutionRequote                  PublicApiErrorCode = 6000
	PublicApiErrorCodeExecutionRejected                 PublicApiErrorCode = 6001
)

type ErrorResponse struct {
	Code         PublicApiErrorCode `json:"code"`
	ErrorMessage string             `json:"error_message"`
	Description  *string            `json:"description,omitempty"`
}

type WsErrorResponse struct {
	ID           string             `json:"id"`
	Code         PublicApiErrorCode `json:"code"`
	ErrorMessage string             `json:"error_message"`
	Description  *string            `json:"description,omitempty"`
}

type DecimalString string

type Money struct {
	Amount   *DecimalString `json:"amount,omitempty"`
	Currency *string        `json:"currency,omitempty"`
}

type UInt64String string

type DeviationString string

type InstrumentName string

type PositiveDecimalString string

type ClosePositionVolumeString string

type InstrumentVolumeString PositiveDecimalString

type InstrumentPriceString PositiveDecimalString

type TradingSubscriptionType string

const (
	TradingSubscriptionTypeTransactions TradingSubscriptionType = "transactions"
	TradingSubscriptionTypeAccountState TradingSubscriptionType = "account_state"
	TradingSubscriptionTypeInstruments  TradingSubscriptionType = "instruments"
)

type TradingEventType string

const (
	TradingEventTypeTradingStateSnapshot TradingEventType = "trading_state_snapshot"
	TradingEventTypeTransactionEvent     TradingEventType = "transaction_event"
	TradingEventTypeAccountStateEvent    TradingEventType = "account_state_event"
	TradingEventTypeInstrumentEvent      TradingEventType = "instrument_event"
)

type InstrumentEventAction string

const (
	InstrumentEventActionNew InstrumentEventAction = "new"
	InstrumentEventActionUpd InstrumentEventAction = "upd"
	InstrumentEventActionDel InstrumentEventAction = "del"
)

type TradingEventStatus string

const (
	TradingEventStatusSuccess  TradingEventStatus = "success"
	TradingEventStatusFailed   TradingEventStatus = "failed"
	TradingEventStatusRejected TradingEventStatus = "rejected"
)

type TradingRequestType string

const (
	TradingRequestTypeOpenPosition  TradingRequestType = "open_position"
	TradingRequestTypeClosePosition TradingRequestType = "close_position"
	TradingRequestTypeCreateOrder   TradingRequestType = "create_order"
	TradingRequestTypeModifyOrder   TradingRequestType = "modify_order"
	TradingRequestTypeCancelOrder   TradingRequestType = "cancel_order"
)

type AccountTradingStatus string

const (
	AccountTradingStatusActive    AccountTradingStatus = "active"
	AccountTradingStatusCloseOnly AccountTradingStatus = "close_only"
)

type ExecutionMode string

const (
	ExecutionModeUndefined ExecutionMode = "undefined"
	ExecutionModeInstant   ExecutionMode = "instant"
	ExecutionModeMarket    ExecutionMode = "market"
)

type CalculationMode string

const (
	CalculationModeUndefined       CalculationMode = "undefined"
	CalculationModeForex           CalculationMode = "forex"
	CalculationModeForexNoLeverage CalculationMode = "forex_no_leverage"
	CalculationModeCfd             CalculationMode = "cfd"
	CalculationModeCfdLeverage     CalculationMode = "cfd_leverage"
)

type TradeMode string

const (
	TradeModeEnabled         TradeMode = "enabled"
	TradeModeTradingDisabled TradeMode = "trading_disabled"
)

type InstrumentOrderType string

const (
	InstrumentOrderTypeStop      InstrumentOrderType = "stop"
	InstrumentOrderTypeLimit     InstrumentOrderType = "limit"
	InstrumentOrderTypeStoplimit InstrumentOrderType = "stoplimit"
	InstrumentOrderTypeMarket    InstrumentOrderType = "market"
)

type FillingMode string

const (
	FillingModeFok FillingMode = "fok"
	FillingModeIoc FillingMode = "ioc"
	FillingModeBoc FillingMode = "boc"
)

type CommissionType string

const (
	CommissionTypeUndefined      CommissionType = "undefined"
	CommissionTypePerLotPerSide  CommissionType = "per_lot_per_side"
	CommissionTypePerLotPerTrade CommissionType = "per_lot_per_trade"
	CommissionTypePerMillionUsd  CommissionType = "per_million_usd"
)

type OrderReason string

const (
	OrderReasonUndefined         OrderReason = "undefined"
	OrderReasonSl                OrderReason = "sl"
	OrderReasonTp                OrderReason = "tp"
	OrderReasonSo                OrderReason = "so"
	OrderReasonMarginCheckFailed OrderReason = "margin_check_failed"
	OrderReasonDealer            OrderReason = "dealer"
	OrderReasonCloseBy           OrderReason = "close_by"
	OrderReasonStockSplit        OrderReason = "stock_split"
	OrderReasonTradingServer     OrderReason = "trading_server"
)

type Candle struct {
	Time   *time.Time `json:"time,omitempty"`
	Open   *float64   `json:"open,omitempty"`
	High   *float64   `json:"high,omitempty"`
	Low    *float64   `json:"low,omitempty"`
	Close  *float64   `json:"close,omitempty"`
	Volume *float64   `json:"volume,omitempty"`
}

type CandleSide struct {
	Open  *float64 `json:"open,omitempty"`
	High  *float64 `json:"high,omitempty"`
	Low   *float64 `json:"low,omitempty"`
	Close *float64 `json:"close,omitempty"`
}

type CandleHistoryResponseCandlesItem struct {
	Time   *time.Time  `json:"time,omitempty"`
	Open   *float64    `json:"open,omitempty"`
	High   *float64    `json:"high,omitempty"`
	Low    *float64    `json:"low,omitempty"`
	Close  *float64    `json:"close,omitempty"`
	Volume *float64    `json:"volume,omitempty"`
	Bid    *CandleSide `json:"bid,omitempty"`
	Ask    *CandleSide `json:"ask,omitempty"`
}

type CandleHistoryResponse struct {
	Candles []CandleHistoryResponseCandlesItem `json:"candles,omitempty"`
}

type CandleBidAsk struct {
	Time   *time.Time  `json:"time,omitempty"`
	Bid    *CandleSide `json:"bid,omitempty"`
	Ask    *CandleSide `json:"ask,omitempty"`
	Volume *float64    `json:"volume,omitempty"`
}

type WSTick struct {
	Instrument *InstrumentName `json:"instrument,omitempty"`
	Bid        *float64        `json:"bid,omitempty"`
	Ask        *float64        `json:"ask,omitempty"`
	Timestamp  *time.Time      `json:"timestamp,omitempty"`
}

type AccountState struct {
	Balance    DecimalString `json:"balance"`
	Equity     DecimalString `json:"equity"`
	UsedMargin DecimalString `json:"used_margin"`
}

type Order struct {
	OrderID         UInt64String    `json:"order_id"`
	PositionID      *UInt64String   `json:"position_id,omitempty"`
	OrderType       string          `json:"order_type"`
	State           string          `json:"state"`
	Direction       *string         `json:"direction,omitempty"`
	Instrument      *InstrumentName `json:"instrument,omitempty"`
	Price           *DecimalString  `json:"price,omitempty"`
	StopLossPrice   *DecimalString  `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *DecimalString  `json:"take_profit_price,omitempty"`
	CreateTime      time.Time       `json:"create_time"`
	UpdateTime      *time.Time      `json:"update_time,omitempty"`
	Volume          *DecimalString  `json:"volume,omitempty"`
	Reason          *OrderReason    `json:"reason,omitempty"`
}

type Position struct {
	PositionID    UInt64String   `json:"position_id"`
	Direction     string         `json:"direction"`
	Instrument    InstrumentName `json:"instrument"`
	InitialVolume *DecimalString `json:"initial_volume,omitempty"`
	Volume        DecimalString  `json:"volume"`
	OpenPrice     *DecimalString `json:"open_price,omitempty"`
	State         string         `json:"state"`
	MarginRate    *DecimalString `json:"margin_rate,omitempty"`
	CreateTime    time.Time      `json:"create_time"`
	Commission    *DecimalString `json:"commission,omitempty"`
	Swap          *DecimalString `json:"swap,omitempty"`
	RolloverTime  *time.Time     `json:"rollover_time,omitempty"`
}

type ProfitAmount struct {
	Amount   *DecimalString `json:"amount,omitempty"`
	Currency *string        `json:"currency,omitempty"`
}

type Deal struct {
	DealID     UInt64String    `json:"deal_id"`
	OrderID    *UInt64String   `json:"order_id,omitempty"`
	PositionID *UInt64String   `json:"position_id,omitempty"`
	Type       string          `json:"type"`
	Direction  *string         `json:"direction,omitempty"`
	Instrument *InstrumentName `json:"instrument,omitempty"`
	Volume     *DecimalString  `json:"volume,omitempty"`
	Price      *DecimalString  `json:"price,omitempty"`
	Profit     *ProfitAmount   `json:"profit,omitempty"`
	CreateTime time.Time       `json:"create_time"`
	Commission *DecimalString  `json:"commission,omitempty"`
}

type OpenPositionRequest struct {
	Instrument      InstrumentName         `json:"instrument"`
	Side            string                 `json:"side"`
	Volume          InstrumentVolumeString `json:"volume"`
	Price           *InstrumentPriceString `json:"price,omitempty"`
	Deviation       *DeviationString       `json:"deviation,omitempty"`
	StopLossPrice   *InstrumentPriceString `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *InstrumentPriceString `json:"take_profit_price,omitempty"`
	Comment         *string                `json:"comment,omitempty"`
}

type NewLimitOrderRequest struct {
	Instrument      InstrumentName         `json:"instrument"`
	Side            string                 `json:"side"`
	Type            string                 `json:"type"`
	Volume          InstrumentVolumeString `json:"volume"`
	Price           InstrumentPriceString  `json:"price"`
	StopLossPrice   *InstrumentPriceString `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *InstrumentPriceString `json:"take_profit_price,omitempty"`
	Comment         *string                `json:"comment,omitempty"`
}

type NewStopOrderRequest struct {
	Instrument      InstrumentName         `json:"instrument"`
	Side            string                 `json:"side"`
	Type            string                 `json:"type"`
	Volume          InstrumentVolumeString `json:"volume"`
	Price           InstrumentPriceString  `json:"price"`
	StopLossPrice   *InstrumentPriceString `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *InstrumentPriceString `json:"take_profit_price,omitempty"`
	Comment         *string                `json:"comment,omitempty"`
}

type NewSltpOrderRequest struct {
	PositionID      UInt64String           `json:"position_id"`
	Type            string                 `json:"type"`
	StopLossPrice   *InstrumentPriceString `json:"stop_loss_price,omitempty"`
	TakeProfitPrice *InstrumentPriceString `json:"take_profit_price,omitempty"`
	Comment         *string                `json:"comment,omitempty"`
}

type OperationStatusResponse struct {
	OperationID     UInt64String        `json:"operation_id"`
	Status          string              `json:"status"`
	RequestType     *TradingRequestType `json:"request_type,omitempty"`
	ClientRequestID *string             `json:"client_request_id,omitempty"`
	ErrorCode       *PublicApiErrorCode `json:"error_code,omitempty"`
	ErrorMessage    *string             `json:"error_message,omitempty"`
	Description     *string             `json:"description,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

type AckResponse struct {
	OperationID     *UInt64String `json:"operation_id,omitempty"`
	ClientRequestID *string       `json:"client_request_id,omitempty"`
	Status          string        `json:"status"`
}

type AccountSettings struct {
	Currency        string               `json:"currency"`
	Leverage        string               `json:"leverage"`
	MarginCallLevel *DecimalString       `json:"margin_call_level,omitempty"`
	StopoutLevel    *DecimalString       `json:"stopout_level,omitempty"`
	TradeMode       TradeMode            `json:"trade_mode"`
	AccountStatus   AccountTradingStatus `json:"account_status"`
	ExecutionMode   ExecutionMode        `json:"execution_mode"`
}

type AccountDetailsResponse struct {
	AccountID   UInt64String     `json:"account_id"`
	StreamID    string           `json:"stream_id"`
	AccountType string           `json:"account_type"`
	AccountName *string          `json:"account_name,omitempty"`
	CreateDate  time.Time        `json:"create_date"`
	IsDemo      bool             `json:"is_demo"`
	Settings    *AccountSettings `json:"settings,omitempty"`
}

type OrderHistoryItem struct {
	EventTime time.Time `json:"event_time"`
	Order     Order     `json:"order"`
}

type OrdersHistoryResponseRange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

type OrdersHistoryResponse struct {
	Items      []OrderHistoryItem          `json:"items"`
	NextCursor *string                     `json:"next_cursor,omitempty"`
	HasMore    *bool                       `json:"has_more,omitempty"`
	Range      *OrdersHistoryResponseRange `json:"range,omitempty"`
}

type DealHistoryItem struct {
	EventTime time.Time `json:"event_time"`
	Deal      Deal      `json:"deal"`
}

type DealsHistoryResponseRange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

type DealsHistoryResponse struct {
	Items      []DealHistoryItem          `json:"items"`
	NextCursor *string                    `json:"next_cursor,omitempty"`
	HasMore    *bool                      `json:"has_more,omitempty"`
	Range      *DealsHistoryResponseRange `json:"range,omitempty"`
}

type InstrumentNameListResponse struct {
	Instruments []InstrumentName `json:"instruments,omitempty"`
}

type SwapMultiplier struct {
	Day        *string `json:"day,omitempty"`
	Multiplier *int    `json:"multiplier,omitempty"`
}

type InstrumentSession struct {
	TradeMode     *TradeMode `json:"trade_mode,omitempty"`
	WeekStartTime *string    `json:"week_start_time,omitempty"`
	WeekEndTime   *string    `json:"week_end_time,omitempty"`
}

type CommissionSettings struct {
	CommissionType  *CommissionType `json:"commission_type,omitempty"`
	CommissionValue *Money          `json:"commission_value,omitempty"`
}

type InstrumentConditionResponse struct {
	Instrument         InstrumentName        `json:"instrument"`
	Description        *string               `json:"description,omitempty"`
	InternationalName  *string               `json:"international_name,omitempty"`
	Category           *string               `json:"category,omitempty"`
	BaseCurrency       *string               `json:"base_currency,omitempty"`
	QuoteCurrency      *string               `json:"quote_currency,omitempty"`
	MarginCurrency     *string               `json:"margin_currency,omitempty"`
	PointDigits        *int                  `json:"point_digits,omitempty"`
	CalcMode           *CalculationMode      `json:"calc_mode,omitempty"`
	ExecMode           *ExecutionMode        `json:"exec_mode,omitempty"`
	MarginPercent      *DecimalString        `json:"margin_percent,omitempty"`
	ContractSize       *DecimalString        `json:"contract_size,omitempty"`
	VolumeMin          *DecimalString        `json:"volume_min,omitempty"`
	VolumeMax          *DecimalString        `json:"volume_max,omitempty"`
	VolumeStep         *DecimalString        `json:"volume_step,omitempty"`
	SwapLong           *DecimalString        `json:"swap_long,omitempty"`
	SwapShort          *DecimalString        `json:"swap_short,omitempty"`
	SwapMultipliers    []SwapMultiplier      `json:"swap_multipliers,omitempty"`
	TradeMode          *TradeMode            `json:"trade_mode,omitempty"`
	OrderTypes         []InstrumentOrderType `json:"order_types,omitempty"`
	FillingModes       []FillingMode         `json:"filling_modes,omitempty"`
	TradeSessions      []InstrumentSession   `json:"trade_sessions,omitempty"`
	CommissionSettings *CommissionSettings   `json:"commission_settings,omitempty"`
}

type GlobalRestRateLimit struct {
	Limit         int `json:"limit"`
	WindowSeconds int `json:"window_seconds"`
}

type HttpMethod string

const (
	HttpMethodGet    HttpMethod = "GET"
	HttpMethodPost   HttpMethod = "POST"
	HttpMethodPut    HttpMethod = "PUT"
	HttpMethodPatch  HttpMethod = "PATCH"
	HttpMethodDelete HttpMethod = "DELETE"
)

type ApiRateLimit struct {
	Limit         int `json:"limit"`
	WindowSeconds int `json:"window_seconds"`
}

type OperationRequestLimits struct {
	MaxCandlesPerRequest            *int    `json:"max_candles_per_request,omitempty"`
	MaxCandlesPerRequestDescription *string `json:"max_candles_per_request_description,omitempty"`
	HistoryRangeDays                *int    `json:"history_range_days,omitempty"`
	HistoryAgeDays                  *int    `json:"history_age_days,omitempty"`
}

type RestMethodLimits struct {
	APIOperationID string                  `json:"api_operation_id"`
	HttpMethod     HttpMethod              `json:"http_method"`
	Path           string                  `json:"path"`
	RateLimit      ApiRateLimit            `json:"rate_limit"`
	Limits         *OperationRequestLimits `json:"limits,omitempty"`
}

type RestLimits struct {
	GlobalAccountRate GlobalRestRateLimit `json:"global_account_rate"`
	Methods           []RestMethodLimits  `json:"methods"`
}

type WebSocketTokenBucketLimit struct {
	Limit         int     `json:"limit"`
	WindowSeconds float64 `json:"window_seconds"`
	Burst         int     `json:"burst"`
}

type WebSocketStrikeLimits struct {
	RefillAmount int `json:"refill_amount"`
	Threshold    int `json:"threshold"`
	PeriodMs     int `json:"period_ms"`
}

type WebSocketGlobalAccountLimits struct {
	MaxActiveConnections   int                       `json:"max_active_connections"`
	MaxInboundMessageBytes int                       `json:"max_inbound_message_bytes"`
	ConnectionRate         WebSocketTokenBucketLimit `json:"connection_rate"`
	InboundMessageRate     WebSocketTokenBucketLimit `json:"inbound_message_rate"`
	Strikes                WebSocketStrikeLimits     `json:"strikes"`
}

type WebSocketEndpointLimits struct {
	APIOperationID            string                               `json:"api_operation_id"`
	HttpMethod                HttpMethod                           `json:"http_method"`
	Path                      string                               `json:"path"`
	ConnectionRate            WebSocketTokenBucketLimit            `json:"connection_rate"`
	InboundMessageRate        WebSocketTokenBucketLimit            `json:"inbound_message_rate"`
	SubscriptionOperationRate map[string]WebSocketTokenBucketLimit `json:"subscription_operation_rate"`
}

type WebSocketLimits struct {
	GlobalAccountLimits WebSocketGlobalAccountLimits `json:"global_account_limits"`
	Endpoints           []WebSocketEndpointLimits    `json:"endpoints"`
}

type ApiLimits struct {
	Rest      RestLimits      `json:"rest"`
	Websocket WebSocketLimits `json:"websocket"`
}

type LimitsResponse struct {
	Limits ApiLimits `json:"limits"`
}

type TradingEventsSubscription struct {
	Event       string           `json:"event"`
	Instruments []InstrumentName `json:"instruments"`
}

type WSEventsCommandRequestData struct {
	ID          string                    `json:"id"`
	Subscribe   TradingEventsSubscription `json:"subscribe"`
	Unsubscribe TradingEventsSubscription `json:"unsubscribe"`
}

type WSEventsSubscribeRequestData struct {
	ID        string                    `json:"id"`
	Subscribe TradingEventsSubscription `json:"subscribe"`
}

type WSEventsUnsubscribeRequestData struct {
	ID          string                    `json:"id"`
	Unsubscribe TradingEventsSubscription `json:"unsubscribe"`
}

type TradingTransactionsSubscription struct {
	Event string `json:"event"`
}

type TradingAccountStateSubscription struct {
	Event string `json:"event"`
}

type TradingHmrSubscription struct {
	Event       string           `json:"event"`
	Instruments []InstrumentName `json:"instruments"`
}

type TradingInstrumentsSubscription struct {
	Event       string           `json:"event"`
	Instruments []InstrumentName `json:"instruments"`
}

type WSTicksSubscribeRequestDataSubscribe struct {
	Event                    string           `json:"event"`
	Instruments              []InstrumentName `json:"instruments"`
	SendLastTicksOnSubscribe *bool            `json:"send-last-ticks-on-subscribe,omitempty"`
}

type WSTicksSubscribeRequestData struct {
	ID        string                               `json:"id"`
	Subscribe WSTicksSubscribeRequestDataSubscribe `json:"subscribe"`
}

type AccountStateEventPayload struct {
	AccountState AccountState `json:"account_state"`
}

type TradingStateSnapshot struct {
	Orders       []Order      `json:"orders,omitempty"`
	Positions    []Position   `json:"positions,omitempty"`
	AccountState AccountState `json:"account_state"`
}

type TransactionAccountState struct {
	Balance    DecimalString `json:"balance"`
	Equity     DecimalString `json:"equity"`
	UsedMargin DecimalString `json:"used_margin"`
	Leverage   string        `json:"leverage"`
}

type TransactionPayload struct {
	Orders       []Order                  `json:"orders,omitempty"`
	Positions    []Position               `json:"positions,omitempty"`
	Deals        []Deal                   `json:"deals,omitempty"`
	AccountState *TransactionAccountState `json:"account_state,omitempty"`
}

type HmrPeriodEventType string

const (
	HmrPeriodEventTypeRegular  HmrPeriodEventType = "regular"
	HmrPeriodEventTypePeriodic HmrPeriodEventType = "periodic"
)

type HmrPeriod struct {
	PeriodID    UInt64String       `json:"period_id"`
	EventType   HmrPeriodEventType `json:"event_type"`
	Instruments []InstrumentName   `json:"instruments"`
	Leverage    string             `json:"leverage"`
	StartTime   string             `json:"start_time"`
	EndTime     string             `json:"end_time"`
}

type WSTradingEvent struct {
	EventType        string                `json:"event_type"`
	Payload          TradingStateSnapshot  `json:"payload"`
	OperationID      *UInt64String         `json:"operation_id,omitempty"`
	ClientRequestID  *string               `json:"client_request_id,omitempty"`
	Status           *TradingEventStatus   `json:"status,omitempty"`
	ErrorCode        *PublicApiErrorCode   `json:"error_code,omitempty"`
	ErrorMessage     *string               `json:"error_message,omitempty"`
	Description      *string               `json:"description,omitempty"`
	EventTime        time.Time             `json:"event_time"`
	Action           InstrumentEventAction `json:"action"`
	Periods          []HmrPeriod           `json:"periods"`
	UpsertedPeriods  []HmrPeriod           `json:"upserted_periods"`
	RemovedPeriodIds []UInt64String        `json:"removed_period_ids"`
}

type WSTradingStateSnapshotEvent struct {
	EventType string               `json:"event_type"`
	Payload   TradingStateSnapshot `json:"payload"`
}

type WSTradingTransactionEvent struct {
	EventType       string              `json:"event_type"`
	OperationID     *UInt64String       `json:"operation_id,omitempty"`
	ClientRequestID *string             `json:"client_request_id,omitempty"`
	Status          *TradingEventStatus `json:"status,omitempty"`
	ErrorCode       *PublicApiErrorCode `json:"error_code,omitempty"`
	ErrorMessage    *string             `json:"error_message,omitempty"`
	Description     *string             `json:"description,omitempty"`
	EventTime       *time.Time          `json:"event_time,omitempty"`
	Payload         TransactionPayload  `json:"payload"`
}

type WSAccountStateEvent struct {
	EventType string                   `json:"event_type"`
	EventTime time.Time                `json:"event_time"`
	Payload   AccountStateEventPayload `json:"payload"`
}

type WSInstrumentEvent struct {
	EventType string                      `json:"event_type"`
	EventTime time.Time                   `json:"event_time"`
	Action    InstrumentEventAction       `json:"action"`
	Payload   InstrumentConditionResponse `json:"payload"`
}

type WSHmrSnapshotEvent struct {
	EventType string      `json:"event_type"`
	Periods   []HmrPeriod `json:"periods"`
}

type WSHmrUpdateEvent struct {
	EventType        string         `json:"event_type"`
	UpsertedPeriods  []HmrPeriod    `json:"upserted_periods"`
	RemovedPeriodIds []UInt64String `json:"removed_period_ids"`
}
