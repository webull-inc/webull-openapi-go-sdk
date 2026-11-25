package instrument

import (
	"context"
	"encoding/json"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// FuturesInstrument represents a futures contract.
type FuturesInstrument struct {
	Symbol         string `json:"symbol,omitempty"`
	InstrumentID   string `json:"instrument_id,omitempty"`
	ContractID     string `json:"contract_id,omitempty"`
	ExchangeCode   string `json:"exchange_code,omitempty"`
	Code           string `json:"code,omitempty"`
	Name           string `json:"name,omitempty"`
	Currency       string `json:"currency,omitempty"`
	ContractMonth  string `json:"contract_month,omitempty"`
	SettlementDate string `json:"settlement_date,omitempty"`
	// Size is the contract multiplier (e.g. "50.0"). json.Number keeps the
	// exact decimal text and accepts both a JSON number and a numeric string.
	Size json.Number `json:"size,omitempty"`
	// Unit is the contract pricing unit (e.g. index points, US dollars).
	Unit             string `json:"unit,omitempty"`
	MinTick          string `json:"min_tick,omitempty"`
	FirstNoticeDate  string `json:"first_notice_date,omitempty"`
	LastNoticeDate   string `json:"last_notice_date,omitempty"`
	FirstTradingDate string `json:"first_trading_date,omitempty"`
	LastTradingDate  string `json:"last_trading_date,omitempty"`
	ContractType     string `json:"contract_type,omitempty"`
	Settlement       string `json:"settlement,omitempty"`
	ProductClassID   int    `json:"product_class_id,omitempty"`
	ProductClassName string `json:"product_class_name,omitempty"`
	Status           string `json:"status,omitempty"`
}

// FuturesInstrumentsRequest holds parameters for GetFuturesInstruments.
type FuturesInstrumentsRequest struct {
	Category webull.Category
	Symbols  string
	Code     string
	Status   string
}

// GetFuturesInstruments returns a list of futures contracts.
//
// API: GET /trading/instruments/futures/contracts/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesInstruments(ctx context.Context, req FuturesInstrumentsRequest) ([]FuturesInstrument, error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"category": string(req.Category),
	}
	if req.Symbols != "" {
		query["symbols"] = req.Symbols
	}
	if req.Code != "" {
		query["code"] = req.Code
	}
	if req.Status != "" {
		query["status"] = req.Status
	}
	var instruments []FuturesInstrument
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/futures/contracts/list", query, &instruments)
	if err != nil {
		return nil, err
	}
	return instruments, nil
}
