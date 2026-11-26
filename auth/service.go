package auth

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides authentication-related API methods.
type Service struct {
	client *webull.Client
}

// NewService creates an auth Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}
