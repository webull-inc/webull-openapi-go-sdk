package quotes

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides market data (quotes) API methods for stocks, crypto,
// futures, and event contracts.
type Service struct {
	client *webull.Client
}

// NewService creates a quotes Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}
