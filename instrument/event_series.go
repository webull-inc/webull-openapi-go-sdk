package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// EventSeries represents an event series.
type EventSeries struct {
	Category  string `json:"category,omitempty"`
	SeriesID  string `json:"series_id,omitempty"`
	Symbol    string `json:"symbol,omitempty"`
	Name      string `json:"name,omitempty"`
	Frequency string `json:"frequency,omitempty"`
}

// EventSeriesRequest holds parameters for ListEventSeries (v3 cursor pagination).
type EventSeriesRequest struct {
	Category webull.Category
	Symbols  string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListEventSeries returns event series using cursor pagination. Echo the
// returned PaginationKey to fetch the next page.
//
// API: GET /trading/instruments/event-contracts/series/list (v3)
// Supported regions: US
func (s *Service) ListEventSeries(ctx context.Context, req EventSeriesRequest) (*webull.PaginatedResult[EventSeries], error) {
	query := make(map[string]string)
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Symbols != "" {
		query["symbols"] = req.Symbols
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[EventSeries]
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/event-contracts/series/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
