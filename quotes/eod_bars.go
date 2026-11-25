package quotes

import (
	"context"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// EodBar represents an end-of-day bar for an instrument.
type EodBar struct {
	InstrumentID string `json:"instrument_id,omitempty"`
	Symbol       string `json:"symbol,omitempty"`
	TradeDate    string `json:"trade_date,omitempty"`
	Open         string `json:"open,omitempty"`
	High         string `json:"high,omitempty"`
	Low          string `json:"low,omitempty"`
	Close        string `json:"close,omitempty"`
	Volume       string `json:"volume,omitempty"`
	Amount       string `json:"amount,omitempty"`
}

// EodBarRequest holds parameters for GetEodBar.
type EodBarRequest struct {
	// InstrumentIDs is a comma-separated list of instrument ids (max 200).
	InstrumentIDs string
	// Date is the deadline date (UTC, yyyy-MM-dd); defaults to the latest date.
	Date string
	// Count is the number of trailing trading days (default 1, max 800).
	Count int
}

// GetEodBar queries end-of-day market data by instrument id (JP only).
//
// API: GET /market-data/eod-bars (v3)
// Supported regions: JP only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) GetEodBar(ctx context.Context, req EodBarRequest) ([]EodBar, error) {
	if req.InstrumentIDs == "" {
		return nil, &webull.ValidationError{Field: "instrument_ids", Message: "required"}
	}
	query := map[string]string{
		"instrument_ids": req.InstrumentIDs,
	}
	if req.Date != "" {
		query["date"] = req.Date
	}
	count := req.Count
	if count <= 0 {
		count = 1
	}
	query["count"] = fmt.Sprintf("%d", count)

	var bars []EodBar
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/eod-bars", query, &bars)
	if err != nil {
		return nil, err
	}
	return bars, nil
}
