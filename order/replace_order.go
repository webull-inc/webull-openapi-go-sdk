package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ReplaceOrderRequest is the request body for ReplaceOrder.
type ReplaceOrderRequest struct {
	AccountID          string           `json:"account_id"`
	ClientComboOrderID string           `json:"client_combo_order_id,omitempty"`
	ModifyOrders       []TradeOrderItem `json:"modify_orders"`
}

// ReplaceOrder modifies one or more existing orders.
//
// API: POST /trading/orders/replace (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) ReplaceOrder(ctx context.Context, req *ReplaceOrderRequest) (*TradeOrderResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if len(req.ModifyOrders) == 0 {
		return nil, &webull.ValidationError{Field: "modify_orders", Message: "required"}
	}
	var resp TradeOrderResponse
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/trading/orders/replace", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
