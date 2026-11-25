package instrument

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides instrument-related API methods.
type Service struct {
	client *webull.Client
}

// NewService creates an instrument Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}
