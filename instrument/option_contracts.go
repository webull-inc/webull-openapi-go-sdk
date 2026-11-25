package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// OptionContract represents a single option contract profile.
type OptionContract struct {
	InstrumentID     string `json:"instrument_id,omitempty"`
	Symbol           string `json:"symbol,omitempty"`
	OptionSymbol     string `json:"option_symbol,omitempty"`
	UnderlyingSymbol string `json:"underlying_symbol,omitempty"`
	RootSymbol       string `json:"root_symbol,omitempty"`
	Name             string `json:"name,omitempty"`
	Category         string `json:"category,omitempty"`
	OptionType       string `json:"option_type,omitempty"`
	Style            string `json:"style,omitempty"`
	StrikePrice      string `json:"strike_price,omitempty"`
	ExpireDate       string `json:"expire_date,omitempty"`
	Multiplier       string `json:"multiplier,omitempty"`
	Status           string `json:"status,omitempty"`
	ExchangeCode     string `json:"exchange_code,omitempty"`
	Currency         string `json:"currency,omitempty"`
}

// OptionContractsRequest holds parameters for ListOptionContracts (v3 cursor pagination).
type OptionContractsRequest struct {
	// Category defaults to US_OPTION when empty.
	Category          webull.Category
	OptionSymbols     string
	UnderlyingSymbols string
	Status            string
	StartDate         string
	EndDate           string
	RootSymbol        string
	OptionType        string
	Style             string
	StrikePriceGte    string
	StrikePriceLte    string
	Ppind             string
	ShowDeliverables  string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListOptionContracts returns option contract profiles using cursor pagination.
// Echo the returned PaginationKey to fetch the next page.
//
// API: GET /trading/instruments/options/contracts/list (v3)
// Supported regions: US
func (s *Service) ListOptionContracts(ctx context.Context, req OptionContractsRequest) (*webull.PaginatedResult[OptionContract], error) {
	category := req.Category
	if category == "" {
		category = webull.CategoryUSOption
	}
	query := map[string]string{
		"category": string(category),
	}
	if req.OptionSymbols != "" {
		query["option_symbols"] = req.OptionSymbols
	}
	if req.UnderlyingSymbols != "" {
		query["underlying_symbols"] = req.UnderlyingSymbols
	}
	if req.Status != "" {
		query["status"] = req.Status
	}
	if req.StartDate != "" {
		query["start_date"] = req.StartDate
	}
	if req.EndDate != "" {
		query["end_date"] = req.EndDate
	}
	if req.RootSymbol != "" {
		query["root_symbol"] = req.RootSymbol
	}
	if req.OptionType != "" {
		query["option_type"] = req.OptionType
	}
	if req.Style != "" {
		query["style"] = req.Style
	}
	if req.StrikePriceGte != "" {
		query["strike_price_gte"] = req.StrikePriceGte
	}
	if req.StrikePriceLte != "" {
		query["strike_price_lte"] = req.StrikePriceLte
	}
	if req.Ppind != "" {
		query["ppind"] = req.Ppind
	}
	if req.ShowDeliverables != "" {
		query["show_deliverables"] = req.ShowDeliverables
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[OptionContract]
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/options/contracts/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
