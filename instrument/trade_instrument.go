package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// TradeInstrumentInfo represents trade-side instrument details.
type TradeInstrumentInfo struct {
	InstrumentID        string `json:"instrument_id,omitempty"`
	Symbol              string `json:"symbol,omitempty"`
	Name                string `json:"name,omitempty"`
	ShortName           string `json:"short_name,omitempty"`
	InstrumentType      string `json:"instrument_type,omitempty"`
	InstrumentSuperType string `json:"instrument_super_type,omitempty"`
	BuyUnit             string `json:"buy_unit,omitempty"`
	TradePolicy         string `json:"trade_policy,omitempty"`
	MarginRatio         string `json:"margin_ratio,omitempty"`
	Market              string `json:"market,omitempty"`
	Cusip               string `json:"cusip,omitempty"`
	ExchangeCode        string `json:"exchange_code,omitempty"`
	ListStatus          string `json:"list_status,omitempty"`
	Currency            string `json:"currency,omitempty"`
	Marginable          string `json:"marginable,omitempty"`
	Shortable           string `json:"shortable,omitempty"`
	FractionalTrading   string `json:"fractional_trading,omitempty"`
}

// GetTradeInstrumentDetail returns trade-side instrument details by instrument ID.
//
// API: GET /trade/instrument (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) GetTradeInstrumentDetail(ctx context.Context, instrumentID string) (*TradeInstrumentInfo, error) {
	if instrumentID == "" {
		return nil, &webull.ValidationError{Field: "instrument_id", Message: "required"}
	}
	query := map[string]string{"instrument_id": instrumentID}
	var info TradeInstrumentInfo
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trade/instrument", query, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}
