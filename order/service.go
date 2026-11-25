package order

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// Service provides order-related API methods.
type Service struct {
	client *webull.Client
}

// NewService creates an order Service backed by the given Client.
func NewService(c *webull.Client) *Service {
	return &Service{client: c}
}

// TradeOrderResponse is the common response for place, replace, and cancel operations.
type TradeOrderResponse struct {
	ClientOrderID      string `json:"client_order_id,omitempty"`
	OrderID            string `json:"order_id,omitempty"`
	ClientComboOrderID string `json:"client_combo_order_id,omitempty"`
	ComboOrderID       string `json:"combo_order_id,omitempty"`
}
