package quotes

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// Watchlist represents a user watchlist.
type Watchlist struct {
	WatchlistID string `json:"watchlist_id,omitempty"`
	Name        string `json:"name,omitempty"`
	Sort        int    `json:"sort,omitempty"`
	CreateTime  string `json:"create_time,omitempty"`
	UpdateTime  string `json:"update_time,omitempty"`
}

// WatchlistCreateResponse represents the response from creating a watchlist.
type WatchlistCreateResponse struct {
	WatchlistID string `json:"watchlist_id,omitempty"`
}

// GetWatchlists returns all watchlists for the current user.
//
// API: GET /market-data/watchlists/list
func (s *Service) GetWatchlists(ctx context.Context) ([]Watchlist, error) {
	var watchlists []Watchlist
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/watchlists/list", nil, &watchlists)
	if err != nil {
		return nil, err
	}
	return watchlists, nil
}

// CreateWatchlistRequest holds parameters for CreateWatchlist.
type CreateWatchlistRequest struct {
	Name string `json:"name"`
	Sort *int   `json:"sort,omitempty"`
}

// CreateWatchlist creates a new watchlist. Maximum 20 watchlists can be created.
//
// API: POST /market-data/watchlists/create
func (s *Service) CreateWatchlist(ctx context.Context, req CreateWatchlistRequest) (*WatchlistCreateResponse, error) {
	if req.Name == "" {
		return nil, &webull.ValidationError{Field: "name", Message: "required"}
	}
	var resp WatchlistCreateResponse
	err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/watchlists/create", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateWatchlistRequest holds parameters for UpdateWatchlist.
type UpdateWatchlistRequest struct {
	WatchlistID string `json:"watchlist_id"`
	Name        string `json:"name,omitempty"`
	Sort        *int   `json:"sort,omitempty"`
}

// UpdateWatchlist updates an existing watchlist's properties.
//
// API: POST /market-data/watchlists/update
func (s *Service) UpdateWatchlist(ctx context.Context, req UpdateWatchlistRequest) error {
	if req.WatchlistID == "" {
		return &webull.ValidationError{Field: "watchlist_id", Message: "required"}
	}
	var result *bool
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/watchlists/update", req, &result); err != nil {
		return err
	}
	return checkApplied("/market-data/watchlists/update", result)
}

// deleteWatchlistRequest is the internal request body for DeleteWatchlist.
type deleteWatchlistRequest struct {
	WatchlistID string `json:"watchlist_id"`
}

// DeleteWatchlist deletes a watchlist and all instruments in it. This operation is irreversible.
//
// API: POST /market-data/watchlists/delete
func (s *Service) DeleteWatchlist(ctx context.Context, watchlistID string) error {
	if watchlistID == "" {
		return &webull.ValidationError{Field: "watchlist_id", Message: "required"}
	}
	req := deleteWatchlistRequest{WatchlistID: watchlistID}
	var result *bool
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/watchlists/delete", req, &result); err != nil {
		return err
	}
	return checkApplied("/market-data/watchlists/delete", result)
}
