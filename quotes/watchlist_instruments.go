package quotes

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// WatchlistInstrument represents an instrument in a watchlist.
type WatchlistInstrument struct {
	InstrumentID string `json:"instrument_id,omitempty"`
	Symbol       string `json:"symbol,omitempty"`
	Name         string `json:"name,omitempty"`
	ExchangeCode string `json:"exchange_code,omitempty"`
	Category     string `json:"category,omitempty"`
	Sort         int    `json:"sort,omitempty"`
	AddedTime    string `json:"added_time,omitempty"`
}

// WatchlistInstrumentsResponse represents the response containing watchlist instruments.
type WatchlistInstrumentsResponse struct {
	WatchlistID string                `json:"watchlist_id,omitempty"`
	Instruments []WatchlistInstrument `json:"instruments,omitempty"`
}

// WatchlistInstrumentParam represents a parameter for adding/updating/removing instruments.
type WatchlistInstrumentParam struct {
	Symbol   string          `json:"symbol"`
	Category webull.Category `json:"category"`
	Sort     *int            `json:"sort,omitempty"`
}

// GetWatchlistInstruments returns all instruments in a watchlist.
//
// API: GET /market-data/watchlists/instruments/list
func (s *Service) GetWatchlistInstruments(ctx context.Context, watchlistID string) (*WatchlistInstrumentsResponse, error) {
	if watchlistID == "" {
		return nil, &webull.ValidationError{Field: "watchlist_id", Message: "required"}
	}
	query := map[string]string{
		"watchlist_id": watchlistID,
	}
	var resp WatchlistInstrumentsResponse
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/watchlists/instruments/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// watchlistInstrumentsRequest is the internal request body for instrument operations.
type watchlistInstrumentsRequest struct {
	WatchlistID string                     `json:"watchlist_id"`
	Instruments []WatchlistInstrumentParam `json:"instruments"`
}

// AddWatchlistInstruments adds instruments to a watchlist.
//
// API: POST /market-data/watchlists/instruments/add
func (s *Service) AddWatchlistInstruments(ctx context.Context, watchlistID string, instruments []WatchlistInstrumentParam) error {
	if watchlistID == "" {
		return &webull.ValidationError{Field: "watchlist_id", Message: "required"}
	}
	if len(instruments) == 0 {
		return &webull.ValidationError{Field: "instruments", Message: "required"}
	}
	req := watchlistInstrumentsRequest{
		WatchlistID: watchlistID,
		Instruments: instruments,
	}
	var result *bool
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/watchlists/instruments/add", req, &result); err != nil {
		return err
	}
	return checkApplied("/market-data/watchlists/instruments/add", result)
}

// RemoveWatchlistInstruments removes instruments from a watchlist.
//
// API: POST /market-data/watchlists/instruments/remove
func (s *Service) RemoveWatchlistInstruments(ctx context.Context, watchlistID string, instruments []WatchlistInstrumentParam) error {
	if watchlistID == "" {
		return &webull.ValidationError{Field: "watchlist_id", Message: "required"}
	}
	if len(instruments) == 0 {
		return &webull.ValidationError{Field: "instruments", Message: "required"}
	}
	req := watchlistInstrumentsRequest{
		WatchlistID: watchlistID,
		Instruments: instruments,
	}
	var result *bool
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/watchlists/instruments/remove", req, &result); err != nil {
		return err
	}
	return checkApplied("/market-data/watchlists/instruments/remove", result)
}

// UpdateWatchlistInstruments updates instruments in a watchlist (replaces all instruments).
//
// API: POST /market-data/watchlists/instruments/update
func (s *Service) UpdateWatchlistInstruments(ctx context.Context, watchlistID string, instruments []WatchlistInstrumentParam) error {
	if watchlistID == "" {
		return &webull.ValidationError{Field: "watchlist_id", Message: "required"}
	}
	if len(instruments) == 0 {
		return &webull.ValidationError{Field: "instruments", Message: "required"}
	}
	req := watchlistInstrumentsRequest{
		WatchlistID: watchlistID,
		Instruments: instruments,
	}
	var result *bool
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/watchlists/instruments/update", req, &result); err != nil {
		return err
	}
	return checkApplied("/market-data/watchlists/instruments/update", result)
}
