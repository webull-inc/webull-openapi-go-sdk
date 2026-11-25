package account

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// AccountBalanceInfo represents account balance information.
type AccountBalanceInfo struct {
	TotalAssetCurrency           string          `json:"total_asset_currency,omitempty"`
	TotalCashBalance             string          `json:"total_cash_balance,omitempty"`
	TotalMarketValue             string          `json:"total_market_value,omitempty"`
	TotalUnrealizedProfitLoss    string          `json:"total_unrealized_profit_loss,omitempty"`
	TotalNetLiquidationValue     string          `json:"total_net_liquidation_value,omitempty"`
	TotalDayProfitLoss           string          `json:"total_day_profit_loss,omitempty"`
	DayTradesLeft                string          `json:"day_trades_left,omitempty"`
	MaintenanceMargin            string          `json:"maintenance_margin,omitempty"`
	UsedMargin                   string          `json:"used_margin,omitempty"`
	UsedMarginForOpenOrder       string          `json:"used_margin_for_open_order,omitempty"`
	OneDayUsedMargin             string          `json:"one_day_used_margin,omitempty"`
	OneDayUsedMarginForOpenOrder string          `json:"one_day_used_margin_for_open_order,omitempty"`
	InitMargin                   string          `json:"init_margin,omitempty"`
	IntradayMargin               string          `json:"intraday_margin,omitempty"`
	MarginExcess                 string          `json:"margin_excess,omitempty"`
	MarginRatio                  string          `json:"margin_ratio,omitempty"`
	OpenMarginCalls              []string        `json:"open_margin_calls,omitempty"`
	AccountCurrencyAssets        []CurrencyAsset `json:"account_currency_assets,omitempty"`
}

// CurrencyAsset represents a single currency's asset details within an account.
type CurrencyAsset struct {
	Currency                string `json:"currency,omitempty"`
	CashBalance             string `json:"cash_balance,omitempty"`
	MarketValue             string `json:"market_value,omitempty"`
	SettledCash             string `json:"settled_cash,omitempty"`
	UnsettledCash           string `json:"unsettled_cash,omitempty"`
	BuyingPower             string `json:"buying_power,omitempty"`
	OneDayBuyingPower       string `json:"one_day_buying_power,omitempty"`
	UnrealizedProfitLoss    string `json:"unrealized_profit_loss,omitempty"`
	AvailableWithdrawal     string `json:"available_withdrawal,omitempty"`
	HeldAmount              string `json:"held_amount,omitempty"`
	FrozenAmount            string `json:"frozen_amount,omitempty"`
	InterestsUnpaid         string `json:"interests_unpaid,omitempty"`
	NetLiquidationValue     string `json:"net_liquidation_value,omitempty"`
	OptionBuyingPower       string `json:"option_buying_power,omitempty"`
	DayBuyingPower          string `json:"day_buying_power,omitempty"`
	OvernightBuyingPower    string `json:"overnight_buying_power,omitempty"`
	NightTradingBuyingPower string `json:"night_trading_buying_power,omitempty"`
	DayProfitLoss           string `json:"day_profit_loss,omitempty"`
	UsedMargin              string `json:"used_margin,omitempty"`
	UsedMarginForOpenOrder  string `json:"used_margin_for_open_order,omitempty"`
	InitMargin              string `json:"init_margin,omitempty"`
	MaintenanceMargin       string `json:"maintenance_margin,omitempty"`
	IntradayMargin          string `json:"intraday_margin,omitempty"`
	MarginExcess            string `json:"margin_excess,omitempty"`
	MarginRatio             string `json:"margin_ratio,omitempty"`
}

// GetBalance returns the account balance for the given account ID.
//
// totalAssetCurrency is optional: when provided, it sets the currency used to
// convert total assets (server default is HKD when omitted).
//
// API: GET /trading/assets/balances/get (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) GetBalance(ctx context.Context, accountID string, totalAssetCurrency ...string) (*AccountBalanceInfo, error) {
	if accountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{"account_id": accountID}
	if len(totalAssetCurrency) > 0 && totalAssetCurrency[0] != "" {
		query["total_asset_currency"] = totalAssetCurrency[0]
	}
	var info AccountBalanceInfo
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/assets/balances/get", query, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}
