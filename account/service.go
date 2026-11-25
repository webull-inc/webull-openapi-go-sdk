package account

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides account-related API methods.
type Service struct {
	client *webull.Client
}

// NewService creates an account Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}
