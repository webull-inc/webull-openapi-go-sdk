package quotes

import (
	"context"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ============================================================================
// Crypto Bars
// ============================================================================

// CryptoBarsRequest holds parameters for GetCryptoBars.
type CryptoBarsRequest struct {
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

// GetCryptoBars returns historical K-line bars for one or more crypto instruments.
//
// API: GET /market-data/crypto/bars/list (v3)
// Supported regions: US
func (s *Service) GetCryptoBars(ctx context.Context, req CryptoBarsRequest) ([]NBar, error) {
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
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/crypto/bars/list", query, &bars)
	if err != nil {
		return nil, err
	}
	return bars, nil
}

// ============================================================================
// Crypto Snapshot
// ============================================================================

// CryptoSnapshotRequest holds parameters for GetCryptoSnapshots.
type CryptoSnapshotRequest struct {
	Symbols  string
	Category webull.Category
}

// GetCryptoSnapshots returns market data snapshots for one or more crypto instruments.
//
// API: GET /market-data/crypto/snapshots/list (v3)
// Supported regions: US
func (s *Service) GetCryptoSnapshots(ctx context.Context, req CryptoSnapshotRequest) ([]Snapshot, error) {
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
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/crypto/snapshots/list", query, &snapshots)
	if err != nil {
		return nil, err
	}
	return snapshots, nil
}
