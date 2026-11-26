package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// PriceRange represents a price range with step for an event market.
type PriceRange struct {
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
	Step  string `json:"step,omitempty"`
}

// EventMarket represents an event contract (market).
type EventMarket struct {
	SeriesID        string       `json:"series_id,omitempty"`
	SeriesSymbol    string       `json:"series_symbol,omitempty"`
	SeriesName      string       `json:"series_name,omitempty"`
	EventSymbol     string       `json:"event_symbol,omitempty"`
	EventName       string       `json:"event_name,omitempty"`
	InstrumentID    string       `json:"instrument_id,omitempty"`
	Symbol          string       `json:"symbol,omitempty"`
	Name            string       `json:"name,omitempty"`
	YesCondition    string       `json:"yes_condition,omitempty"`
	LastTradingDate string       `json:"last_trading_date,omitempty"`
	Status          string       `json:"status,omitempty"`
	TradableStatus  string       `json:"tradable_status,omitempty"`
	CanCloseEarly   bool         `json:"can_close_early,omitempty"`
	ExpectedExpDate string       `json:"expected_exp_date,omitempty"`
	LatestExpDate   string       `json:"latest_exp_date,omitempty"`
	PayoutDate      string       `json:"payout_date,omitempty"`
	Fractionable    bool         `json:"fractionable,omitempty"`
	PriceRanges     []PriceRange `json:"price_ranges,omitempty"`
}

// EventMarketsRequest holds parameters for ListEventInstruments (v3 cursor pagination).
type EventMarketsRequest struct {
	SeriesSymbol        string
	EventSymbol         string
	Symbols             string
	ExpirationDateAfter string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListEventInstruments returns event contracts (markets) using cursor
// pagination. Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/instruments/event-contracts/markets/list (v3)
// Supported regions: US
func (s *Service) ListEventInstruments(ctx context.Context, req EventMarketsRequest) (*webull.PaginatedResult[EventMarket], error) {
	query := make(map[string]string)
	if req.SeriesSymbol != "" {
		query["series_symbol"] = req.SeriesSymbol
	}
	if req.EventSymbol != "" {
		query["event_symbol"] = req.EventSymbol
	}
	if req.Symbols != "" {
		query["symbols"] = req.Symbols
	}
	if req.ExpirationDateAfter != "" {
		query["expiration_date_after"] = req.ExpirationDateAfter
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[EventMarket]
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/event-contracts/markets/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
