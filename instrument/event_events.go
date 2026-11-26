package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// EventEvent represents an event within a series.
type EventEvent struct {
	SeriesID          string `json:"series_id,omitempty"`
	Symbol            string `json:"symbol,omitempty"`
	Name              string `json:"name,omitempty"`
	Status            string `json:"status,omitempty"`
	ShortName         string `json:"short_name,omitempty"`
	StrikeDate        string `json:"strike_date,omitempty"`
	StrikePeriod      string `json:"strike_period,omitempty"`
	MutuallyExclusive bool   `json:"mutually_exclusive,omitempty"`
}

// EventEventsRequest holds parameters for GetEventEvents.
type EventEventsRequest struct {
	SeriesSymbol string
	Symbols      string
	Status       string
}

// GetEventEvents returns a list of events.
//
// API: GET /trading/instruments/event-contracts/events/list (v3)
// Supported regions: US
func (s *Service) GetEventEvents(ctx context.Context, req EventEventsRequest) ([]EventEvent, error) {
	query := make(map[string]string)
	if req.SeriesSymbol != "" {
		query["series_symbol"] = req.SeriesSymbol
	}
	if req.Symbols != "" {
		query["symbols"] = req.Symbols
	}
	if req.Status != "" {
		query["status"] = req.Status
	}
	var events []EventEvent
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/event-contracts/events/list", query, &events)
	if err != nil {
		return nil, err
	}
	return events, nil
}
