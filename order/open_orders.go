package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// OpenOrdersRequest holds parameters for ListOpenOrders (v3 cursor pagination).
type OpenOrdersRequest struct {
	AccountID string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListOpenOrders returns currently open (pending) orders for the given account
// using cursor pagination. Echo the returned PaginationKey for the next page.
//
// API: GET /trading/orders/open-orders/list (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) ListOpenOrders(ctx context.Context, req OpenOrdersRequest) (*webull.PaginatedResult[OrderHistory], error) {
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{
		"account_id": req.AccountID,
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[OrderHistory]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/orders/open-orders/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
