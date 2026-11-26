package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// TradeDateType represents the type of a trading day.
type TradeDateType string

const (
	// TradeDateTypeFullDay indicates a full trading day.
	TradeDateTypeFullDay TradeDateType = "FULL_DAY"
	// TradeDateTypeHalfDay indicates a half trading day (early close).
	TradeDateTypeHalfDay TradeDateType = "HALF_DAY"
)

// TradeCalendar represents a single entry in the trade calendar response.
type TradeCalendar struct {
	// TradeDay is the trading date in yyyy-MM-dd format (e.g. "2025-01-02").
	TradeDay string `json:"trade_day"`
	// TradeDateType indicates whether it is a full day or half day.
	TradeDateType TradeDateType `json:"trade_date_type"`
}

// TradeCalendarRequest holds parameters for GetTradeCalendar.
type TradeCalendarRequest struct {
	// Market is the market code (e.g. "US", "HK").
	Market string
	// Start is the start date in yyyy-MM-dd format (inclusive).
	Start string
	// End is the end date in yyyy-MM-dd format (inclusive).
	End string
}

// GetTradeCalendar returns the trade calendar for the specified market and date range.
// It lists all trading days within the range, along with whether each is a full or half day.
//
// API: GET /trade/calendar (v3)
// Supported regions: US, HK
func (s *Service) GetTradeCalendar(ctx context.Context, req TradeCalendarRequest) ([]TradeCalendar, error) {
	if req.Market == "" {
		return nil, &webull.ValidationError{Field: "market", Message: "required"}
	}
	if req.Start == "" {
		return nil, &webull.ValidationError{Field: "start", Message: "required"}
	}
	if req.End == "" {
		return nil, &webull.ValidationError{Field: "end", Message: "required"}
	}

	query := map[string]string{
		"market": req.Market,
		"start":  req.Start,
		"end":    req.End,
	}

	var calendars []TradeCalendar
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trade/calendar", query, &calendars)
	if err != nil {
		return nil, err
	}
	return calendars, nil
}
