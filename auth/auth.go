package auth

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// GetConfig queries the application configuration, including whether 2FA is enabled.
//
// API: GET /openapi/config (v3)
// Supported regions: US, HK, JP
func (s *Service) GetConfig(ctx context.Context) (*ConfigResponse, error) {
	var resp ConfigResponse
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/openapi/config", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateToken creates a new 2FA token. An existing token can be passed to
// associate the new server-side token with a previously persisted value.
//
// API: POST /auth/tokens/create (v3)
// Supported regions: US, HK, JP
func (s *Service) CreateToken(ctx context.Context, req *CreateTokenRequest) (*TokenInfo, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	var info TokenInfo
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/auth/tokens/create", req, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// CheckToken checks the current status of a 2FA token.
//
// API: POST /auth/tokens/check (v3)
// Supported regions: US, HK, JP
func (s *Service) CheckToken(ctx context.Context, req *CheckTokenRequest) (*TokenInfo, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.Token == "" {
		return nil, &webull.ValidationError{Field: "token", Message: "required"}
	}
	var info TokenInfo
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/auth/tokens/check", req, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// RefreshToken refreshes an expired 2FA token.
//
// API: POST /auth/tokens/refresh (v3)
// Supported regions: US, HK, JP
func (s *Service) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*TokenInfo, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.Token == "" {
		return nil, &webull.ValidationError{Field: "token", Message: "required"}
	}
	var info TokenInfo
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/auth/tokens/refresh", req, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}
