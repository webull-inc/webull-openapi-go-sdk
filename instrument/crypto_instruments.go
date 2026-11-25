package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// CryptoInstrumentDetail represents a cryptocurrency instrument.
type CryptoInstrumentDetail struct {
	InstrumentID string `json:"instrument_id,omitempty"`
	Symbol       string `json:"symbol,omitempty"`
	Name         string `json:"name,omitempty"`
	ExchangeCode string `json:"exchange_code,omitempty"`
	Currency     string `json:"currency,omitempty"`
	Category     string `json:"category,omitempty"`
	Status       string `json:"status,omitempty"`
	LotSize      string `json:"lot_size,omitempty"`
	MinTradeAmt  string `json:"min_trade_amt,omitempty"`
	MaxTradeAmt  string `json:"max_trade_amt,omitempty"`
	MinTradeQty  string `json:"min_trade_qty,omitempty"`
	MaxTradeQty  string `json:"max_trade_qty,omitempty"`
	PriceStep    string `json:"price_step,omitempty"`
}

// CryptoInstrumentsRequest holds parameters for ListCryptoInstruments (v3 cursor pagination).
type CryptoInstrumentsRequest struct {
	Category webull.Category
	Symbols  string
	Status   string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListCryptoInstruments returns cryptocurrency instrument profiles using
// cursor pagination. Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/instruments/crypto/profiles/list (v3)
// Supported regions: US
func (s *Service) ListCryptoInstruments(ctx context.Context, req CryptoInstrumentsRequest) (*webull.PaginatedResult[CryptoInstrumentDetail], error) {
	query := map[string]string{}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Symbols != "" {
		query["symbols"] = req.Symbols
	}
	if req.Status != "" {
		query["status"] = req.Status
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[CryptoInstrumentDetail]
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/crypto/profiles/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
