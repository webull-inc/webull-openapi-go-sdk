package webull

import "fmt"

// APIError represents a non-2xx response from the Webull API.
type APIError struct {
	HTTPStatus int    `json:"-"`
	ErrorCode  string `json:"error_code"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("webull: http %d, code=%s, message=%s", e.HTTPStatus, e.ErrorCode, e.Message)
}

// Category returns a coarse ErrorCode classifying this error by HTTP status.
func (e *APIError) Category() ErrorCode {
	return CategoryForStatus(e.HTTPStatus)
}

// Is reports whether this error matches target, enabling errors.Is checks
// against ErrorCode sentinels. For example:
//
//	if errors.Is(err, webull.ErrRateLimited) { ... }
//
// matches when the response's HTTP status maps to that category.
func (e *APIError) Is(target error) bool {
	code, ok := target.(ErrorCode)
	if !ok {
		return false
	}
	return e.Category() == code
}

// RegionError describes an API method that is not available in a region.
// The SDK's service methods do not return it: region availability is enforced
// by the server, which answers with an APIError. The type is provided for
// callers that perform their own region checks.
type RegionError struct {
	Method    string
	Region    Region
	Supported []Region
}

func (e *RegionError) Error() string {
	return fmt.Sprintf("webull: %s not supported in region %s (supported: %v)", e.Method, e.Region, e.Supported)
}

// Is matches the ErrRegionNotSupported sentinel so callers can write
// errors.Is(err, webull.ErrRegionNotSupported).
func (e *RegionError) Is(target error) bool {
	code, ok := target.(ErrorCode)
	return ok && code == ErrRegionNotSupported
}

// ValidationError indicates a missing or invalid request parameter.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("webull: validation: %s: %s", e.Field, e.Message)
}

// Is matches the ErrInvalidParameter and ErrMissingParameter sentinels so
// callers can write errors.Is(err, webull.ErrInvalidParameter). A "required"
// message maps to ErrMissingParameter; anything else to ErrInvalidParameter.
func (e *ValidationError) Is(target error) bool {
	code, ok := target.(ErrorCode)
	if !ok {
		return false
	}
	if e.Message == "required" {
		return code == ErrMissingParameter || code == ErrInvalidParameter
	}
	return code == ErrInvalidParameter
}
