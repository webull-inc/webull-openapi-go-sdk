package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// BatchPlaceOrderRequest is the request body for BatchPlaceOrder.
type BatchPlaceOrderRequest struct {
	AccountID   string           `json:"account_id"`
	BatchOrders []TradeOrderItem `json:"batch_orders"`
}

// BatchOrderResult represents the result of a single order within a batch.
type BatchOrderResult struct {
	ClientOrderID string `json:"client_order_id,omitempty"`
	OrderID       string `json:"order_id,omitempty"`
	ErrorCode     string `json:"error_code,omitempty"`
	Message       string `json:"message,omitempty"`
}

// TradeBatchPlaceResponse is the response for BatchPlaceOrder.
type TradeBatchPlaceResponse struct {
	Total       int                `json:"total,omitempty"`
	Success     int                `json:"success,omitempty"`
	Failed      int                `json:"failed,omitempty"`
	BatchOrders []BatchOrderResult `json:"batch_orders,omitempty"`
}

// BatchPlaceOrder submits multiple orders in a single request.
//
// API: POST /trading/orders/batch-place (v3)
// Supported regions: US only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) BatchPlaceOrder(ctx context.Context, req *BatchPlaceOrderRequest) (*TradeBatchPlaceResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if len(req.BatchOrders) == 0 {
		return nil, &webull.ValidationError{Field: "batch_orders", Message: "required"}
	}
	var resp TradeBatchPlaceResponse
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/trading/orders/batch-place", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
