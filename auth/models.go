package auth

// ConfigResponse is the response from GET /openapi/config.
type ConfigResponse struct {
	TokenCheckEnabled bool `json:"token_check_enabled"`
}

// TokenInfo represents a 2FA access token returned by the API.
type TokenInfo struct {
	Token   string `json:"token"`
	Expires int64  `json:"expires"`
	Status  string `json:"status"`
}

// CreateTokenRequest is the request body for creating a new token.
type CreateTokenRequest struct {
	Token string `json:"token,omitempty"`
}

// CheckTokenRequest is the request body for checking token status.
type CheckTokenRequest struct {
	Token string `json:"token"`
}

// RefreshTokenRequest is the request body for refreshing an expired token.
type RefreshTokenRequest struct {
	Token string `json:"token"`
}
