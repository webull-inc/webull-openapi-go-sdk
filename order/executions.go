package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// OrderExecution represents a single order execution record.
type OrderExecution struct {
	ExecutionID    string `json:"execution_id,omitempty"`
	OrderID        string `json:"order_id,omitempty"`
	ClientOrderID  string `json:"client_order_id,omitempty"`
	Symbol         string `json:"symbol,omitempty"`
	ExecutionTime  string `json:"execution_time,omitempty"`
	Status         string `json:"status,omitempty"`
	Side           string `json:"side,omitempty"`
	OrderType      string `json:"order_type,omitempty"`
	TotalQuantity  string `json:"total_quantity,omitempty"`
	LimitPrice     string `json:"limit_price,omitempty"`
	FilledQuantity string `json:"filled_quantity,omitempty"`
	FilledPrice    string `json:"filled_price,omitempty"`
	LeavesQty      string `json:"leaves_qty,omitempty"`
	TotalFilledQty string `json:"total_filled_qty,omitempty"`
	ExecutionType  string `json:"execution_type,omitempty"`
}

// OrderExecutionsRequest holds parameters for ListOrderExecutions.
type OrderExecutionsRequest struct {
	AccountID string
	// ClientOrderID optionally filters executions to a single order.
	ClientOrderID string
	// StartDate and EndDate bound the query window (format: yyyy-MM-dd).
	StartDate string
	EndDate   string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListOrderExecutions queries order execution records within a date range
// using cursor pagination. Echo the returned PaginationKey for the next page.
//
// API: GET /trading/orders/executions/list (v3)
// Supported regions: HK only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) ListOrderExecutions(ctx context.Context, req OrderExecutionsRequest) (*webull.PaginatedResult[OrderExecution], error) {
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{
		"account_id": req.AccountID,
	}
	if req.ClientOrderID != "" {
		query["client_order_id"] = req.ClientOrderID
	}
	if req.StartDate != "" {
		query["start_date"] = req.StartDate
	}
	if req.EndDate != "" {
		query["end_date"] = req.EndDate
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[OrderExecution]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/orders/executions/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
