package activity

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides activity-related API methods.
type Service struct {
	client *webull.Client
}

// NewService creates an activity Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}
