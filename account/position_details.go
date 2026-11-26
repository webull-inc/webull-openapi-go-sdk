package account

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// AccountPositionDetailsInfo represents detailed position information (JP only).
type AccountPositionDetailsInfo struct {
	ID                      string `json:"id,omitempty"`
	AccountID               string `json:"account_id,omitempty"`
	Quantity                string `json:"quantity,omitempty"`
	MarketValue             string `json:"market_value,omitempty"`
	Symbol                  string `json:"symbol,omitempty"`
	SymbolName              string `json:"symbol_name,omitempty"`
	Currency                string `json:"currency,omitempty"`
	AccountTaxType          string `json:"account_tax_type,omitempty"`
	InstrumentID            string `json:"instrument_id,omitempty"`
	ContractID              string `json:"contract_id,omitempty"`
	HoldType                string `json:"hold_type,omitempty"`
	MarginType              string `json:"margin_type,omitempty"`
	AveragePrice            string `json:"average_price,omitempty"`
	UnrealizedPL            string `json:"unrealized_pl,omitempty"`
	BaseCurrency            string `json:"base_currency,omitempty"`
	FxRate                  string `json:"fx_rate,omitempty"`
	BaseCurrencyMarketValue string `json:"base_currency_market_value,omitempty"`
	ExchangeCode            string `json:"exchange_code,omitempty"`
}

// PositionDetailsRequest holds parameters for ListPositionDetails (v3 cursor pagination).
type PositionDetailsRequest struct {
	AccountID    string
	InstrumentID string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListPositionDetails returns detailed position information using cursor
// pagination. Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/assets/positions/get (v3)
// Supported regions: JP only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) ListPositionDetails(ctx context.Context, req PositionDetailsRequest) (*webull.PaginatedResult[AccountPositionDetailsInfo], error) {
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if req.InstrumentID == "" {
		return nil, &webull.ValidationError{Field: "instrument_id", Message: "required"}
	}
	query := map[string]string{
		"account_id":    req.AccountID,
		"instrument_id": req.InstrumentID,
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[AccountPositionDetailsInfo]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/assets/positions/get", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
