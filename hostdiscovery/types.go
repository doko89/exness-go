// Code generated from docs/openapi/host-discovery.public.yaml (Exness Host Discovery API v1.0.0). DO NOT EDIT.
// Regenerate by re-running the generator against the OpenAPI file.

package hostdiscovery

type UInt64String string

type AccessPointResponse struct {
	AccessPoint string       `json:"access_point"`
	AccountID   UInt64String `json:"account_id"`
}

type ErrorResponseWithDescription struct {
	Code         int     `json:"code"`
	ErrorMessage string  `json:"error_message"`
	Description  *string `json:"description,omitempty"`
}
