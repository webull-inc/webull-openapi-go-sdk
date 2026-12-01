package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// CancelOrderRequest is the request body for CancelOrder.
type CancelOrderRequest struct {
	AccountID     string `json:"account_id"`
	ClientOrderID string `json:"client_order_id"`
}

// CancelOrder cancels an existing order.
//
// API: POST /trading/orders/cancel (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) CancelOrder(ctx context.Context, req *CancelOrderRequest) (*TradeOrderResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if req.ClientOrderID == "" {
		return nil, &webull.ValidationError{Field: "client_order_id", Message: "required"}
	}
	var resp TradeOrderResponse
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/trading/orders/cancel", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
