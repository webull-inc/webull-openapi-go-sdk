package quotes

import (
	"context"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ============================================================================
// Futures Bars
// ============================================================================

// FuturesBarsRequest holds parameters for GetFuturesBars.
type FuturesBarsRequest struct {
	Symbols          string
	Category         webull.Category
	Timespan         string
	Count            int
	RealTimeRequired bool
	// StartTime / EndTime bound the bar range as epoch-millisecond timestamps
	// (optional). Zero means not set.
	StartTime int64
	EndTime   int64
}

// GetFuturesBars returns historical K-line bars for one or more futures contracts.
//
// API: GET /market-data/futures/bars/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesBars(ctx context.Context, req FuturesBarsRequest) ([]NBar, error) {
	if req.Symbols == "" {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	if req.Timespan == "" {
		return nil, &webull.ValidationError{Field: "timespan", Message: "required"}
	}
	query := map[string]string{
		"symbols":  req.Symbols,
		"category": string(req.Category),
		"timespan": req.Timespan,
	}
	if req.Count > 0 {
		query["count"] = fmt.Sprintf("%d", req.Count)
	}
	if req.RealTimeRequired {
		query["real_time_required"] = "true"
	}
	if req.StartTime > 0 {
		query["start_time"] = fmt.Sprintf("%d", req.StartTime)
	}
	if req.EndTime > 0 {
		query["end_time"] = fmt.Sprintf("%d", req.EndTime)
	}
	var bars []NBar
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/futures/bars/list", query, &bars)
	if err != nil {
		return nil, err
	}
	return bars, nil
}

// ============================================================================
// Futures Snapshot
// ============================================================================

// FuturesSnapshotRequest holds parameters for GetFuturesSnapshots.
type FuturesSnapshotRequest struct {
	Symbols  string
	Category webull.Category
}

// GetFuturesSnapshots returns market data snapshots for one or more futures contracts.
//
// API: GET /market-data/futures/snapshots/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesSnapshots(ctx context.Context, req FuturesSnapshotRequest) ([]Snapshot, error) {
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
	var snapshots []Snapshot
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/futures/snapshots/list", query, &snapshots)
	if err != nil {
		return nil, err
	}
	return snapshots, nil
}

// ============================================================================
// Futures Depth
// ============================================================================

// FuturesDepthRequest holds parameters for GetFuturesDepth.
type FuturesDepthRequest struct {
	Symbol   string
	Category webull.Category
	Depth    int
}

// GetFuturesDepth returns depth-of-book data for a single futures contract.
//
// API: GET /market-data/futures/depths/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesDepth(ctx context.Context, req FuturesDepthRequest) (*Quote, error) {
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
	var quote Quote
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/futures/depths/list", query, &quote)
	if err != nil {
		return nil, err
	}
	return &quote, nil
}

// ============================================================================
// Futures Tick
// ============================================================================

// FuturesTickRequest holds parameters for GetFuturesTicks.
type FuturesTickRequest struct {
	Symbol   string
	Category webull.Category
	Count    int
}

// GetFuturesTicks returns tick-by-tick trade data for a single futures contract.
//
// API: GET /market-data/futures/ticks/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesTicks(ctx context.Context, req FuturesTickRequest) (*Tick, error) {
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
	var tick Tick
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/futures/ticks/list", query, &tick)
	if err != nil {
		return nil, err
	}
	return &tick, nil
}

// ============================================================================
// Futures Footprint
// ============================================================================

// FuturesFootprintRequest holds parameters for GetFuturesFootprint.
type FuturesFootprintRequest struct {
	Symbols          string
	Category         webull.Category
	Timespan         string
	Count            int
	RealTimeRequired bool
	TradingSessions  string
}

// GetFuturesFootprint returns footprint data for one or more futures contracts.
//
// API: GET /market-data/futures/footprints/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesFootprint(ctx context.Context, req FuturesFootprintRequest) ([]Footprint, error) {
	if req.Symbols == "" {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	if req.Timespan == "" {
		return nil, &webull.ValidationError{Field: "timespan", Message: "required"}
	}
	query := map[string]string{
		"symbols":  req.Symbols,
		"category": string(req.Category),
		"timespan": req.Timespan,
	}
	if req.Count > 0 {
		query["count"] = fmt.Sprintf("%d", req.Count)
	}
	if req.RealTimeRequired {
		query["real_time_required"] = "true"
	}
	if req.TradingSessions != "" {
		query["trading_sessions"] = req.TradingSessions
	}
	var footprints []Footprint
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/futures/footprints/list", query, &footprints)
	if err != nil {
		return nil, err
	}
	return footprints, nil
}
