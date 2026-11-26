package webull

// ErrorCode represents a specific error code for categorizing errors.
//
// errors.Is matches an ErrorCode only for errors that carry a category:
//   - *APIError matches the code returned by CategoryForStatus for its HTTP
//     status (ErrAuthFailed, ErrTokenInvalid, ErrRateLimited,
//     ErrServiceUnavailable, ErrServerError, ErrInvalidRequest, or ErrUnknown
//     for a non-error status).
//   - *ValidationError matches ErrMissingParameter and ErrInvalidParameter.
//   - *RegionError matches ErrRegionNotSupported.
//
// Network errors, timeouts and 2FA polling timeouts are returned as wrapped Go
// errors and match none of these codes; the remaining constants are not
// returned by the SDK.
type ErrorCode string

const (
	// Client-side errors
	ErrInvalidRequest     ErrorCode = "INVALID_REQUEST"
	ErrMissingParameter   ErrorCode = "MISSING_PARAMETER"
	ErrInvalidParameter   ErrorCode = "INVALID_PARAMETER"
	ErrRegionNotSupported ErrorCode = "REGION_NOT_SUPPORTED"

	// Authentication errors
	ErrAuthFailed      ErrorCode = "AUTH_FAILED"
	ErrTokenExpired    ErrorCode = "TOKEN_EXPIRED"
	ErrTokenInvalid    ErrorCode = "TOKEN_INVALID"
	Err2FATimeout      ErrorCode = "2FA_TIMEOUT"
	ErrSignatureFailed ErrorCode = "SIGNATURE_FAILED"

	// Network errors
	ErrConnectionFailed ErrorCode = "CONNECTION_FAILED"
	ErrTimeout          ErrorCode = "TIMEOUT"
	ErrDNSError         ErrorCode = "DNS_ERROR"
	ErrProxyError       ErrorCode = "PROXY_ERROR"
	ErrSSL              ErrorCode = "SSL_ERROR"

	// Server errors
	ErrServerError        ErrorCode = "SERVER_ERROR"
	ErrServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
	ErrRateLimited        ErrorCode = "RATE_LIMITED"

	// Endpoint errors
	ErrEndpointResolving ErrorCode = "ENDPOINT_RESOLVING_ERROR"

	// Serialization errors
	ErrSerialization   ErrorCode = "SERIALIZATION_ERROR"
	ErrDeserialization ErrorCode = "DESERIALIZATION_ERROR"

	// Retry errors
	ErrRetryExhausted ErrorCode = "RETRY_EXHAUSTED"

	// Unknown error
	ErrUnknown ErrorCode = "UNKNOWN"
)

// String returns the string representation of the error code.
func (c ErrorCode) String() string {
	return string(c)
}

// Error lets ErrorCode be used as a sentinel target with errors.Is, e.g.
// errors.Is(err, webull.ErrRateLimited).
func (c ErrorCode) Error() string {
	return string(c)
}

// Message returns a human-readable message for the error code.
func (c ErrorCode) Message() string {
	switch c {
	case ErrInvalidRequest:
		return "Invalid request"
	case ErrMissingParameter:
		return "Missing required parameter"
	case ErrInvalidParameter:
		return "Invalid parameter value"
	case ErrRegionNotSupported:
		return "Region not supported for this operation"
	case ErrAuthFailed:
		return "Authentication failed"
	case ErrTokenExpired:
		return "Access token has expired"
	case ErrTokenInvalid:
		return "Access token is invalid"
	case Err2FATimeout:
		return "2FA token verification timed out"
	case ErrSignatureFailed:
		return "Request signature failed"
	case ErrConnectionFailed:
		return "Failed to connect to server"
	case ErrTimeout:
		return "Request timed out"
	case ErrDNSError:
		return "DNS resolution failed"
	case ErrProxyError:
		return "Proxy connection error"
	case ErrSSL:
		return "SSL/TLS error"
	case ErrServerError:
		return "Server error"
	case ErrServiceUnavailable:
		return "Service temporarily unavailable"
	case ErrRateLimited:
		return "Rate limit exceeded"
	case ErrEndpointResolving:
		return "Failed to resolve endpoint"
	case ErrSerialization:
		return "Failed to serialize request"
	case ErrDeserialization:
		return "Failed to deserialize response"
	case ErrRetryExhausted:
		return "All retry attempts failed"
	default:
		return "Unknown error"
	}
}

// CategoryForStatus returns a coarse ErrorCode classification for an HTTP
// status code. It is used by APIError to support errors.Is matching so callers
// can branch on the kind of failure without string-comparing raw codes.
func CategoryForStatus(status int) ErrorCode {
	switch {
	case status == 401:
		return ErrAuthFailed
	case status == 403:
		return ErrTokenInvalid
	case status == 429:
		return ErrRateLimited
	case status == 503:
		return ErrServiceUnavailable
	case status >= 500:
		return ErrServerError
	case status >= 400:
		return ErrInvalidRequest
	default:
		return ErrUnknown
	}
}
