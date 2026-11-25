package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// PlaceOrderRequest is the request body for PlaceOrder.
type PlaceOrderRequest struct {
	AccountID          string           `json:"account_id"`
	ClientComboOrderID string           `json:"client_combo_order_id,omitempty"`
	NewOrders          []TradeOrderItem `json:"new_orders"`
}

// PlaceOrder submits one or more orders for execution.
//
// API: POST /trading/orders/place (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) PlaceOrder(ctx context.Context, req *PlaceOrderRequest) (*TradeOrderResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if len(req.NewOrders) == 0 {
		return nil, &webull.ValidationError{Field: "new_orders", Message: "required"}
	}
	var resp TradeOrderResponse
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/trading/orders/place", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
