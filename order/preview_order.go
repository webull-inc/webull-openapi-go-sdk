package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// CloseContract specifies a contract to close when placing an order.
type CloseContract struct {
	ContractID string `json:"contract_id,omitempty"`
	Quantity   string `json:"quantity,omitempty"`
}

// NoPartyID represents a party identifier for regulatory reporting.
type NoPartyID struct {
	PartyID       string `json:"party_id,omitempty"`
	PartyIDSource string `json:"party_id_source,omitempty"`
	PartyRole     string `json:"party_role,omitempty"`
}

// OrderLeg represents a leg within a multi-leg order (e.g. option spreads).
type OrderLeg struct {
	ID               string `json:"id,omitempty"`
	ClientOrderID    string `json:"client_order_id,omitempty"`
	OrderID          string `json:"order_id,omitempty"`
	Side             string `json:"side,omitempty"`
	Quantity         string `json:"quantity,omitempty"`
	Market           string `json:"market,omitempty"`
	InstrumentType   string `json:"instrument_type,omitempty"`
	Symbol           string `json:"symbol,omitempty"`
	StrikePrice      string `json:"strike_price,omitempty"`
	OptionExpireDate string `json:"option_expire_date,omitempty"`
	OptionType       string `json:"option_type,omitempty"`
}

// TradeOrderItem contains all fields for a single order within a place/preview/replace request.
type TradeOrderItem struct {
	ClientOrderID         string          `json:"client_order_id,omitempty"`
	ComboType             string          `json:"combo_type,omitempty"`
	Market                string          `json:"market,omitempty"`
	InstrumentType        string          `json:"instrument_type,omitempty"`
	Symbol                string          `json:"symbol,omitempty"`
	Side                  string          `json:"side,omitempty"`
	OrderType             string          `json:"order_type,omitempty"`
	TimeInForce           string          `json:"time_in_force,omitempty"`
	Quantity              string          `json:"quantity,omitempty"`
	LimitPrice            string          `json:"limit_price,omitempty"`
	StopPrice             string          `json:"stop_price,omitempty"`
	TrailingLimitPrice    string          `json:"trailing_limit_price,omitempty"`
	TriggerPriceType      string          `json:"trigger_price_type,omitempty"`
	EntrustType           string          `json:"entrust_type,omitempty"`
	SupportTradingSession string          `json:"support_trading_session,omitempty"`
	TrailingType          string          `json:"trailing_type,omitempty"`
	TrailingStopStep      string          `json:"trailing_stop_step,omitempty"`
	CurrentAsk            string          `json:"current_ask,omitempty"`
	CurrentBid            string          `json:"current_bid,omitempty"`
	AccountTaxType        string          `json:"account_tax_type,omitempty"`
	TradeCurrency         string          `json:"trade_currency,omitempty"`
	MarginType            string          `json:"margin_type,omitempty"`
	ExpireDate            string          `json:"expire_date,omitempty"`
	TotalCashAmount       string          `json:"total_cash_amount,omitempty"`
	OptionStrategy        string          `json:"option_strategy,omitempty"`
	EventOutcome          string          `json:"event_outcome,omitempty"`
	AlgoType              string          `json:"algo_type,omitempty"`
	TargetVolPercent      string          `json:"target_vol_percent,omitempty"`
	MaxTargetPercent      string          `json:"max_target_percent,omitempty"`
	AlgoStartTime         string          `json:"algo_start_time,omitempty"`
	AlgoEndTime           string          `json:"algo_end_time,omitempty"`
	PositionIntent        string          `json:"position_intent,omitempty"`
	SenderSubID           string          `json:"sender_sub_id,omitempty"`
	CloseContracts        []CloseContract `json:"close_contracts,omitempty"`
	NoPartyIDs            []NoPartyID     `json:"no_party_ids,omitempty"`
	Legs                  []OrderLeg      `json:"legs,omitempty"`
}

// PreviewOrderRequest is the request body for PreviewOrder.
type PreviewOrderRequest struct {
	AccountID          string           `json:"account_id"`
	ClientComboOrderID string           `json:"client_combo_order_id,omitempty"`
	NewOrders          []TradeOrderItem `json:"new_orders"`
}

// PreviewOrderResponse contains the estimated cost and fees for an order.
type PreviewOrderResponse struct {
	EstimatedCost           string `json:"estimated_cost,omitempty"`
	EstimatedTransactionFee string `json:"estimated_transaction_fee,omitempty"`
	Currency                string `json:"currency,omitempty"`
}

// PreviewOrder previews an order to get estimated cost and fees before placing it.
//
// API: POST /trading/orders/preview (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) PreviewOrder(ctx context.Context, req *PreviewOrderRequest) (*PreviewOrderResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if len(req.NewOrders) == 0 {
		return nil, &webull.ValidationError{Field: "new_orders", Message: "required"}
	}
	var resp PreviewOrderResponse
	err := s.client.DoPost(ctx, webull.ModuleAPI, "/trading/orders/preview", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
