package quotes

import (
	"context"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ============================================================================
// Option Bars
// ============================================================================

// OptionBarsRequest holds parameters for GetOptionBars.
type OptionBarsRequest struct {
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

// GetOptionBars returns historical K-line bars for one or more option contracts.
//
// API: GET /market-data/options/bars/list (v3)
// Supported regions: US, HK
func (s *Service) GetOptionBars(ctx context.Context, req OptionBarsRequest) ([]NBar, error) {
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
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/options/bars/list", query, &bars)
	if err != nil {
		return nil, err
	}
	return bars, nil
}

// ============================================================================
// Option Snapshot
// ============================================================================

// OptionSnapshotRequest holds parameters for GetOptionSnapshots.
type OptionSnapshotRequest struct {
	Symbols  string
	Category webull.Category
}

// GetOptionSnapshots returns market data snapshots for one or more option contracts.
//
// API: GET /market-data/options/snapshots/list (v3)
// Supported regions: US, HK
func (s *Service) GetOptionSnapshots(ctx context.Context, req OptionSnapshotRequest) ([]Snapshot, error) {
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
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/options/snapshots/list", query, &snapshots)
	if err != nil {
		return nil, err
	}
	return snapshots, nil
}

// ============================================================================
// Option Tick
// ============================================================================

// OptionTickRequest holds parameters for GetOptionTicks.
type OptionTickRequest struct {
	Symbol   string
	Category webull.Category
	Count    int
}

// GetOptionTicks returns tick-by-tick trade data for a single option contract.
//
// API: GET /market-data/options/ticks/list (v3)
// Supported regions: US, HK
func (s *Service) GetOptionTicks(ctx context.Context, req OptionTickRequest) (*Tick, error) {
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
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/options/ticks/list", query, &tick)
	if err != nil {
		return nil, err
	}
	return &tick, nil
}
