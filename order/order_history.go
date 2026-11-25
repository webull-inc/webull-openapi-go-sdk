package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// OrderHistoryRequest holds parameters for ListOrderHistory (v3 cursor pagination).
type OrderHistoryRequest struct {
	AccountID string
	// StartTime and EndTime bound the query window (format: yyyy-MM-dd).
	StartTime string
	EndTime   string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListOrderHistory returns historical orders for the given account using
// cursor pagination. Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/orders/historical-orders/list (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) ListOrderHistory(ctx context.Context, req OrderHistoryRequest) (*webull.PaginatedResult[OrderHistory], error) {
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{
		"account_id": req.AccountID,
	}
	if req.StartTime != "" {
		query["start_time"] = req.StartTime
	}
	if req.EndTime != "" {
		query["end_time"] = req.EndTime
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[OrderHistory]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/orders/historical-orders/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
