package quotes

import (
	"context"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ============================================================================
// Stock Snapshot
// ============================================================================

// StockSnapshotRequest holds parameters for GetStockSnapshots.
type StockSnapshotRequest struct {
	Symbols            string
	Category           webull.Category
	ExtendHourRequired bool
	OvernightRequired  bool
}

// GetStockSnapshots returns market data snapshots for one or more stocks.
//
// API: GET /market-data/stocks/snapshots/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetStockSnapshots(ctx context.Context, req StockSnapshotRequest) ([]Snapshot, error) {
	if req.Symbols == "" {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"symbols":  req.Symbols,
		"category": string(req.Category),
	}
	if req.ExtendHourRequired {
		query["extend_hour_required"] = "true"
	}
	if req.OvernightRequired {
		query["overnight_required"] = "true"
	}
	var snapshots []Snapshot
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/stocks/snapshots/list", query, &snapshots)
	if err != nil {
		return nil, err
	}
	return snapshots, nil
}

// ============================================================================
// Stock Quotes (Depth)
// ============================================================================

// StockQuotesRequest holds parameters for GetStockQuotes.
type StockQuotesRequest struct {
	Symbol            string
	Category          webull.Category
	Depth             int
	OvernightRequired bool
}

// GetStockQuotes returns depth-of-book data for a single stock.
//
// API: GET /market-data/stocks/depths/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetStockQuotes(ctx context.Context, req StockQuotesRequest) (*Quote, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"symbol":   req.Symbol,
		"category": string(req.Category),
	}
	if req.Depth > 0 {
		query["depth"] = fmt.Sprintf("%d", req.Depth)
	}
	if req.OvernightRequired {
		query["overnight_required"] = "true"
	}
	var quote Quote
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/stocks/depths/list", query, &quote)
	if err != nil {
		return nil, err
	}
	return &quote, nil
}

// ============================================================================
// Stock Tick
// ============================================================================

// StockTickRequest holds parameters for GetStockTicks.
type StockTickRequest struct {
	Symbol          string
	Category        webull.Category
	Count           int
	TradingSessions string
}

// GetStockTicks returns tick-by-tick trade data for a single stock.
//
// API: GET /market-data/stocks/ticks/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetStockTicks(ctx context.Context, req StockTickRequest) (*Tick, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"symbol":   req.Symbol,
		"category": string(req.Category),
	}
	if req.Count > 0 {
		query["count"] = fmt.Sprintf("%d", req.Count)
	}
	if req.TradingSessions != "" {
		query["trading_sessions"] = req.TradingSessions
	}
	var tick Tick
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/stocks/ticks/list", query, &tick)
	if err != nil {
		return nil, err
	}
	return &tick, nil
}
