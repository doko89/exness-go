package exness

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIError is a non-2xx response from an Exness API.
//
// Exness uses two error envelopes:
//
//   - Numeric:  {"code": 1001, "error_message": "AUTH_INVALID_SIGNATURE", "description": "..."}
//   - String (Partnership operations, some Account errors):
//     {"code": "ValidationError", "message": "...", "details": [...]}
//
// The stable contract is the HTTP status plus Code/CodeString and
// ErrorMessage. Message and Description text may change and must not be
// matched exactly.
type APIError struct {
	StatusCode   int
	Code         int             // numeric code, 0 when the envelope uses a string code
	CodeString   string          // string code (Partnership), "" for numeric envelopes
	ErrorMessage string          // stable name, e.g. AUTH_INVALID_SIGNATURE
	Message      string          // human readable (string-code envelope)
	Description  string          // human readable hint (numeric envelope)
	Details      json.RawMessage // optional validation details
	RetryAfter   string          // Retry-After header, else the body's retry_after field; "" when absent
	Body         []byte          // raw response body, kept for debugging
}

func (e *APIError) Error() string {
	name := e.ErrorMessage
	if name == "" {
		name = e.Message
	}
	if name == "" {
		name = e.CodeString
	}
	if name == "" && e.Code != 0 {
		name = strconv.Itoa(e.Code)
	}
	if name == "" {
		name = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("exness: HTTP %d %s", e.StatusCode, name)
}

// Retryable reports whether retrying the same request (with the same
// idempotency key, where applicable) is sensible.
//
// Trading REQUEST_RATE_LIMIT (3015) is explicitly non-retryable: the client
// should consult the limits endpoint and do local request accounting instead.
// Partnership Throttled and ServiceTransportError are retryable, as are
// gateway 502/503/504 responses and AUTH_RATE_LIMIT (1003, honour Retry-After).
func (e *APIError) Retryable() bool {
	if e.ErrorMessage == "REQUEST_RATE_LIMIT" || e.Code == 3015 {
		return false
	}
	switch e.CodeString {
	case "Throttled", "ServiceTransportError":
		return true
	case "":
		// numeric envelope
	default:
		return false
	}
	if e.Code == 1003 { // AUTH_RATE_LIMIT
		return true
	}
	if e.Code == 2 { // SYSTEM_TEMPORARY_UNAVAILABLE
		return true
	}
	return e.StatusCode >= 500
}

// RetryAfterDelay parses RetryAfter: delta-seconds or an HTTP date (the
// Retry-After header), or an RFC 3339 timestamp (the retry_after body field).
// It returns 0 when the value is absent, unparseable or already past.
func (e *APIError) RetryAfterDelay() time.Duration {
	v := strings.TrimSpace(e.RetryAfter)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	var t time.Time
	if parsed, err := time.Parse(time.RFC3339, v); err == nil {
		t = parsed
	} else if parsed, err := http.ParseTime(v); err == nil {
		t = parsed
	} else {
		return 0
	}
	return max(time.Until(t), 0)
}

type numericErrorEnvelope struct {
	Code         *int   `json:"code"`
	ErrorMessage string `json:"error_message"`
	Message      string `json:"message"`
	Description  string `json:"description"`
	RetryAfter   string `json:"retry_after"`
}

type stringErrorEnvelope struct {
	Code       json.RawMessage `json:"code"`
	Message    string          `json:"message"`
	Details    json.RawMessage `json:"details"`
	RetryAfter string          `json:"retry_after"`
}

func parseAPIError(statusCode int, body []byte, retryAfter string) *APIError {
	e := &APIError{StatusCode: statusCode, RetryAfter: retryAfter, Body: body}
	if len(body) == 0 {
		return e
	}
	// Numeric envelope first: code must be a JSON number.
	var num numericErrorEnvelope
	if err := json.Unmarshal(body, &num); err == nil && num.Code != nil {
		e.Code = *num.Code
		e.ErrorMessage = num.ErrorMessage
		e.Message = num.Message
		e.Description = num.Description
		if e.RetryAfter == "" {
			e.RetryAfter = num.RetryAfter
		}
		return e
	}
	// String-code envelope: code is a JSON string.
	var str stringErrorEnvelope
	if err := json.Unmarshal(body, &str); err == nil && len(str.Code) > 0 && str.Code[0] == '"' {
		var code string
		if err := json.Unmarshal(str.Code, &code); err == nil {
			e.CodeString = code
		}
		e.Message = str.Message
		e.Details = str.Details
		if e.RetryAfter == "" {
			e.RetryAfter = str.RetryAfter
		}
		return e
	}
	return e
}
