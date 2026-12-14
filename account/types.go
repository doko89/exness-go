// Code generated from docs/openapi/account.public.yaml (Exness Account API v1.0.0). DO NOT EDIT.
// Regenerate by re-running the generator against the OpenAPI file.

package account

import (
	"time"
)

type TrialDepositRequest struct {
	Amount string `json:"amount"`
}

type UInt64String string

type EmptyObjectResponse struct{}

type LeverageDesiredRequest struct {
	LeverageDesired int `json:"leverage_desired"`
}

type ExecutionTypeRequest struct {
	ExecutionType string `json:"execution_type"`
}

type AccountBadRequest struct {
	Code         int     `json:"code"`
	ErrorMessage string  `json:"error_message"`
	Description  *string `json:"description,omitempty"`
	Message      *string `json:"message,omitempty"`
}

type GatewayInvalidParameters struct {
	Code         int     `json:"code"`
	ErrorMessage string  `json:"error_message"`
	Description  *string `json:"description,omitempty"`
}

type AccountValidationError struct {
	Code    string  `json:"code"`
	Message *string `json:"message,omitempty"`
}

type GatewayRateLimitError struct {
	Code         int       `json:"code"`
	ErrorMessage string    `json:"error_message"`
	Description  *string   `json:"description,omitempty"`
	RetryAfter   time.Time `json:"retry_after"`
}

type ErrorResponseWithDescription struct {
	Code         int     `json:"code"`
	ErrorMessage string  `json:"error_message"`
	Description  *string `json:"description,omitempty"`
}
