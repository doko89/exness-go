// Code generated from docs/openapi/payments.public.yaml (Exness Payments API v1.0.0). DO NOT EDIT.
// Regenerate by re-running the generator against the OpenAPI file.

package payments

type SignedRequestData struct {
	APIKey         string `json:"api_key"`
	IdempotencyKey string `json:"idempotency_key"`
	Timestamp      int64  `json:"timestamp"`
	SignVersion    int    `json:"sign_version"`
	Method         string `json:"method"`
	Path           string `json:"path"`
	BodyHash       string `json:"body_hash"`
}

type AccountId string

type TransferId string

type Amount string

type TransferDestinationType string

const (
	TransferDestinationTypeOwnAccount    TransferDestinationType = "own_account"
	TransferDestinationTypeAnotherClient TransferDestinationType = "another_client"
)

type TransferRequest struct {
	DestinationType    TransferDestinationType `json:"destination_type"`
	SourceAccount      AccountId               `json:"source_account"`
	DestinationAccount AccountId               `json:"destination_account"`
	Amount             Amount                  `json:"amount"`
}

type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type TransferCreated struct {
	TransferID  TransferId `json:"transfer_id"`
	Source      Money      `json:"source"`
	Destination Money      `json:"destination"`
}

type AccountBalance struct {
	AccountID AccountId `json:"account_id"`
	Balance   string    `json:"balance"`
	Currency  string    `json:"currency"`
}

type Transfer struct {
	TransferID TransferId `json:"transfer_id"`
	Status     string     `json:"status"`
}

type PublicApiErrorCode int

const (
	PublicApiErrorCodeSystemTemporaryUnavailable      PublicApiErrorCode = 2
	PublicApiErrorCodeSystemInternalError             PublicApiErrorCode = 3
	PublicApiErrorCodeAuthInvalidAPIKey               PublicApiErrorCode = 1000
	PublicApiErrorCodeAuthInvalidSignature            PublicApiErrorCode = 1001
	PublicApiErrorCodeAuthPermissionDenied            PublicApiErrorCode = 1002
	PublicApiErrorCodeAccountNotFound                 PublicApiErrorCode = 2000
	PublicApiErrorCodeRequestInvalid                  PublicApiErrorCode = 3000
	PublicApiErrorCodeRequestInvalidParameters        PublicApiErrorCode = 3001
	PublicApiErrorCodeRequestRateLimit                PublicApiErrorCode = 3015
	PublicApiErrorCodeRequestIdempotencyKeyReused     PublicApiErrorCode = 3016
	PublicApiErrorCodeTransferNotSupported            PublicApiErrorCode = 7000
	PublicApiErrorCodeTransferDestinationNotSupported PublicApiErrorCode = 7001
	PublicApiErrorCodeTransferSourceNotAllowed        PublicApiErrorCode = 7002
	PublicApiErrorCodeOperationNotAllowed             PublicApiErrorCode = 7003
	PublicApiErrorCodeTransferInsufficientFunds       PublicApiErrorCode = 7004
	PublicApiErrorCodeTransferAmountTooSmall          PublicApiErrorCode = 7005
	PublicApiErrorCodeTransferAmountTooLarge          PublicApiErrorCode = 7006
	PublicApiErrorCodeTransferLimitReached            PublicApiErrorCode = 7007
	PublicApiErrorCodeTransferOutcomeUnknown          PublicApiErrorCode = 7008
	PublicApiErrorCodeTransferMtAccountNotSupported   PublicApiErrorCode = 7009
	PublicApiErrorCodeTransferNotFound                PublicApiErrorCode = 7010
)

type ErrorResponse struct {
	Code         PublicApiErrorCode `json:"code"`
	ErrorMessage string             `json:"error_message"`
	Description  string             `json:"description"`
}
