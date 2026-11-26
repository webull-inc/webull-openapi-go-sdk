package streaming

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides streaming market data subscription API methods.
type Service struct {
	client *webull.Client
}

// NewService creates a streaming Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}
