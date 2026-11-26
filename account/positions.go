package account

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// AccountPositionsInfo represents a single position in an account.
type AccountPositionsInfo struct {
	PositionID               string        `json:"position_id,omitempty"`
	Currency                 string        `json:"currency,omitempty"`
	Symbol                   string        `json:"symbol,omitempty"`
	SymbolName               string        `json:"symbol_name,omitempty"`
	OptionStrategy           string        `json:"option_strategy,omitempty"`
	Quantity                 string        `json:"quantity,omitempty"`
	AvailableQuantity        string        `json:"available_quantity,omitempty"`
	CostPrice                string        `json:"cost_price,omitempty"`
	LastPrice                string        `json:"last_price,omitempty"`
	UnrealizedProfitLoss     string        `json:"unrealized_profit_loss,omitempty"`
	UnrealizedProfitLossRate string        `json:"unrealized_profit_loss_rate,omitempty"`
	InstrumentID             string        `json:"instrument_id,omitempty"`
	InstrumentType           string        `json:"instrument_type,omitempty"`
	MarketValue              string        `json:"market_value,omitempty"`
	DayRealizedProfitLoss    string        `json:"day_realized_profit_loss,omitempty"`
	Proportion               string        `json:"proportion,omitempty"`
	EventOutcome             string        `json:"event_outcome,omitempty"`
	AccountTaxType           string        `json:"account_tax_type,omitempty"`
	BaseCurrency             string        `json:"base_currency,omitempty"`
	FxRate                   string        `json:"fx_rate,omitempty"`
	BaseCurrencyMarketValue  string        `json:"base_currency_market_value,omitempty"`
	ExchangeCode             string        `json:"exchange_code,omitempty"`
	Legs                     []PositionLeg `json:"legs,omitempty"`
}

// PositionLeg represents a leg within a position (e.g. option legs).
type PositionLeg struct {
	ItemID                    string `json:"item_id,omitempty"`
	Side                      string `json:"side,omitempty"`
	Quantity                  string `json:"quantity,omitempty"`
	AvailableQuantity         string `json:"available_quantity,omitempty"`
	Symbol                    string `json:"symbol,omitempty"`
	CostPrice                 string `json:"cost_price,omitempty"`
	LastPrice                 string `json:"last_price,omitempty"`
	UnrealizedProfitLoss      string `json:"unrealized_profit_loss,omitempty"`
	AccountTaxType            string `json:"account_tax_type,omitempty"`
	OptionType                string `json:"option_type,omitempty"`
	OptionCategory            string `json:"option_category,omitempty"`
	OptionExpireDate          string `json:"option_expire_date,omitempty"`
	OptionExercisePrice       string `json:"option_exercise_price,omitempty"`
	OptionContractMultiplier  string `json:"option_contract_multiplier,omitempty"`
	OptionContractDeliverable string `json:"option_contract_deliverable,omitempty"`
	InstrumentType            string `json:"instrument_type,omitempty"`
	MarketValue               string `json:"market_value,omitempty"`
	DayProfitLoss             string `json:"day_profit_loss,omitempty"`
	DayRealizedProfitLoss     string `json:"day_realized_profit_loss,omitempty"`
	ExpirationType            string `json:"expiration_type,omitempty"`
	Proportion                string `json:"proportion,omitempty"`
}

// GetPositions returns the positions for the given account ID.
//
// API: GET /trading/assets/positions/list (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) GetPositions(ctx context.Context, accountID string) ([]AccountPositionsInfo, error) {
	if accountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{"account_id": accountID}
	var positions []AccountPositionsInfo
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/assets/positions/list", query, &positions)
	if err != nil {
		return nil, err
	}
	return positions, nil
}
