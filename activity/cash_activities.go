package activity

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// CashActivity represents a single cash activity record.
type CashActivity struct {
	ID              string `json:"id,omitempty"`
	AccountID       string `json:"account_id,omitempty"`
	AccountNumber   string `json:"account_number,omitempty"`
	ActivityType    string `json:"activity_type,omitempty"`
	ActivitySubType string `json:"activity_sub_type,omitempty"`
	Currency        string `json:"currency,omitempty"`
	Market          string `json:"market,omitempty"`
	Symbol          string `json:"symbol,omitempty"`
	TradeDate       string `json:"trade_date,omitempty"`
	NetAmount       string `json:"net_amount,omitempty"`
	BizTime         string `json:"biz_time,omitempty"`
}

// CashActivitiesRequest holds parameters for ListCashActivities.
type CashActivitiesRequest struct {
	AccountID string
	// ActivityTypes is a comma-separated activity type filter (optional).
	ActivityTypes string
	// StartTime and EndTime bound the query window (optional).
	StartTime string
	EndTime   string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListCashActivities queries cash activities by type using cursor pagination.
// Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/activities/cash-activities/list (v3)
// Supported regions: US only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) ListCashActivities(ctx context.Context, req CashActivitiesRequest) (*webull.PaginatedResult[CashActivity], error) {
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{
		"account_id": req.AccountID,
	}
	if req.ActivityTypes != "" {
		query["activity_types"] = req.ActivityTypes
	}
	if req.StartTime != "" {
		query["start_time"] = req.StartTime
	}
	if req.EndTime != "" {
		query["end_time"] = req.EndTime
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[CashActivity]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/activities/cash-activities/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
