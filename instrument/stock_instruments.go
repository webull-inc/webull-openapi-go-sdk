package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// StockInstrumentDetail represents a stock instrument.
type StockInstrumentDetail struct {
	InstrumentID              string `json:"instrument_id,omitempty"`
	Symbol                    string `json:"symbol,omitempty"`
	Name                      string `json:"name,omitempty"`
	ExchangeCode              string `json:"exchange_code,omitempty"`
	Currency                  string `json:"currency,omitempty"`
	Category                  string `json:"category,omitempty"`
	Status                    string `json:"status,omitempty"`
	Fractionable              bool   `json:"fractionable,omitempty"`
	OvernightTradingSupported bool   `json:"overnight_trading_supported,omitempty"`
	MarginRequirementLong     string `json:"margin_requirement_long,omitempty"`
	MarginRequirementShort    string `json:"margin_requirement_short,omitempty"`
	Shortable                 bool   `json:"shortable,omitempty"`
	Marginable                bool   `json:"marginable,omitempty"`
	EasyToBorrow              bool   `json:"easy_to_borrow,omitempty"`
	LotSize                   string `json:"lot_size,omitempty"`
}

// StockInstrumentsRequest holds parameters for ListStockInstruments (v3 cursor pagination).
type StockInstrumentsRequest struct {
	Category    webull.Category
	Symbols     string
	Status      string
	SubCategory string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListStockInstruments returns stock instrument profiles using cursor
// pagination. Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/instruments/stocks/profiles/list (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) ListStockInstruments(ctx context.Context, req StockInstrumentsRequest) (*webull.PaginatedResult[StockInstrumentDetail], error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"category": string(req.Category),
	}
	if req.Symbols != "" {
		query["symbols"] = req.Symbols
	}
	if req.Status != "" {
		query["status"] = req.Status
	}
	if req.SubCategory != "" {
		query["sub_category"] = req.SubCategory
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[StockInstrumentDetail]
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/stocks/profiles/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
