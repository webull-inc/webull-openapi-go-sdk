package quotes

import (
	"context"
	"fmt"
	"strings"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// splitSymbols turns a comma-separated symbols string into a trimmed slice.
// The v3 batch endpoints expect "symbols" as a JSON array, not a CSV string.
func splitSymbols(symbols string) []string {
	parts := strings.Split(symbols, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ============================================================================
// Stock Batch Bars
// ============================================================================

// StockBatchBarsRequest holds parameters for GetStockBatchBars.
type StockBatchBarsRequest struct {
	Symbols          string
	Category         webull.Category
	Timespan         string
	Count            int
	RealTimeRequired bool
	TradingSessions  string
	// StartTime / EndTime bound the bar range as epoch-millisecond timestamps
	// (optional). Zero means not set.
	StartTime int64
	EndTime   int64
	// AdjustType is the optional price adjustment type: NO_ADJ (no adjustment),
	// PRE_ADJ (forward adjustment) or AFTER_ADJ (backward adjustment).
	// Empty means not set.
	AdjustType string
}

// GetStockBatchBars returns historical K-line bars for multiple stocks.
//
// API: POST /market-data/stocks/bars/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetStockBatchBars(ctx context.Context, req StockBatchBarsRequest) (*BatchBarResponse, error) {
	if req.Symbols == "" {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	if req.Timespan == "" {
		return nil, &webull.ValidationError{Field: "timespan", Message: "required"}
	}
	body := map[string]any{
		"symbols":  splitSymbols(req.Symbols),
		"category": string(req.Category),
		"timespan": req.Timespan,
	}
	if req.Count > 0 {
		body["count"] = req.Count
	}
	if req.RealTimeRequired {
		body["real_time_required"] = true
	}
	if req.TradingSessions != "" {
		body["trading_sessions"] = req.TradingSessions
	}
	if req.StartTime > 0 {
		body["start_time"] = req.StartTime
	}
	if req.EndTime > 0 {
		body["end_time"] = req.EndTime
	}
	if req.AdjustType != "" {
		body["adjust_type"] = req.AdjustType
	}
	var resp BatchBarResponse
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/market-data/stocks/bars/list", body, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ============================================================================
// Stock Footprint
// ============================================================================

// StockFootprintRequest holds parameters for GetStockFootprint.
type StockFootprintRequest struct {
	Symbols          string
	Category         webull.Category
	Timespan         string
	Count            int
	RealTimeRequired bool
	TradingSessions  string
}

// GetStockFootprint returns footprint data for one or more stocks.
//
// API: GET /market-data/stocks/footprints/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetStockFootprint(ctx context.Context, req StockFootprintRequest) ([]Footprint, error) {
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
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/stocks/footprints/list", query, &footprints)
	if err != nil {
		return nil, err
	}
	return footprints, nil
}

// ============================================================================
// Stock NOII Bars
// ============================================================================

// StockNoiiBarsRequest holds parameters for GetStockNoiiBars.
type StockNoiiBarsRequest struct {
	Symbol              string
	Category            webull.Category
	ImbalanceActionType string
}

// GetStockNoiiBars returns NOII bar data for a stock during NASDAQ opening/closing auctions.
//
// API: GET /market-data/stocks/noii-bars/list (v3)
// Supported regions: US
func (s *Service) GetStockNoiiBars(ctx context.Context, req StockNoiiBarsRequest) ([]NoiiBar, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	if req.ImbalanceActionType == "" {
		return nil, &webull.ValidationError{Field: "imbalance_action_type", Message: "required"}
	}
	query := map[string]string{
		"symbol":                req.Symbol,
		"category":              string(req.Category),
		"imbalance_action_type": req.ImbalanceActionType,
	}
	var bars []NoiiBar
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/stocks/noii-bars/list", query, &bars)
	if err != nil {
		return nil, err
	}
	return bars, nil
}

// ============================================================================
// Stock NOII Snapshot
// ============================================================================

// StockNoiiSnapshotRequest holds parameters for GetStockNoiiSnapshot.
type StockNoiiSnapshotRequest struct {
	Symbol              string
	Category            webull.Category
	ImbalanceActionType string
}

// GetStockNoiiSnapshot returns the latest NOII snapshot data for a stock.
//
// API: GET /market-data/stocks/noii-snapshots/list (v3)
// Supported regions: US
func (s *Service) GetStockNoiiSnapshot(ctx context.Context, req StockNoiiSnapshotRequest) (*NoiiSnapshot, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	if req.ImbalanceActionType == "" {
		return nil, &webull.ValidationError{Field: "imbalance_action_type", Message: "required"}
	}
	query := map[string]string{
		"symbol":                req.Symbol,
		"category":              string(req.Category),
		"imbalance_action_type": req.ImbalanceActionType,
	}
	var snapshot NoiiSnapshot
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/stocks/noii-snapshots/list", query, &snapshot)
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}
