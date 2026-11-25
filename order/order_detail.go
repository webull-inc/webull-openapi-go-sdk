package order

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ResponseCloseContract represents a close contract in order history responses.
// Note: the response uses "qty" instead of "quantity" used in request types.
type ResponseCloseContract struct {
	ContractID string `json:"contract_id,omitempty"`
	Qty        string `json:"qty,omitempty"`
}

// ResponseOrderLeg represents a leg within an order history response.
type ResponseOrderLeg struct {
	ID                        string `json:"id,omitempty"`
	Quantity                  string `json:"quantity,omitempty"`
	Side                      string `json:"side,omitempty"`
	Market                    string `json:"market,omitempty"`
	InstrumentType            string `json:"instrument_type,omitempty"`
	Symbol                    string `json:"symbol,omitempty"`
	OptionType                string `json:"option_type,omitempty"`
	OptionExpireDate          string `json:"option_expire_date,omitempty"`
	StrikePrice               string `json:"strike_price,omitempty"`
	OptionCategory            string `json:"option_category,omitempty"`
	OptionContractMultiplier  string `json:"option_contract_multiplier,omitempty"`
	OptionContractDeliverable string `json:"option_contract_deliverable,omitempty"`
	ExpirationType            string `json:"expiration_type,omitempty"`
}

// Commission represents commission details for an order.
type Commission struct {
	ActualCommission     string `json:"actual_commission,omitempty"`
	ReceivableCommission string `json:"receivable_commission,omitempty"`
}

// Fee represents a single fee item for an order.
type Fee struct {
	Type            string `json:"type,omitempty"`
	ActualValue     string `json:"actual_value,omitempty"`
	ReceivableValue string `json:"receivable_value,omitempty"`
}

// NOrderItem represents a single order within an OrderHistory response.
type NOrderItem struct {
	ClientOrderID         string                  `json:"client_order_id,omitempty"`
	ComboOrderID          string                  `json:"combo_order_id,omitempty"`
	Symbol                string                  `json:"symbol,omitempty"`
	Side                  string                  `json:"side,omitempty"`
	Status                string                  `json:"status,omitempty"`
	OrderType             string                  `json:"order_type,omitempty"`
	InstrumentType        string                  `json:"instrument_type,omitempty"`
	OrderID               string                  `json:"order_id,omitempty"`
	SupportTradingSession string                  `json:"support_trading_session,omitempty"`
	EntrustType           string                  `json:"entrust_type,omitempty"`
	TotalQuantity         string                  `json:"total_quantity,omitempty"`
	FilledQuantity        string                  `json:"filled_quantity,omitempty"`
	RemainQuantity        string                  `json:"remain_quantity,omitempty"`
	PlaceTime             string                  `json:"place_time,omitempty"`
	PlaceTimeAt           string                  `json:"place_time_at,omitempty"`
	OptionStrategy        string                  `json:"option_strategy,omitempty"`
	FilledTime            string                  `json:"filled_time,omitempty"`
	FilledTimeAt          string                  `json:"filled_time_at,omitempty"`
	FilledPrice           string                  `json:"filled_price,omitempty"`
	TimeInForce           string                  `json:"time_in_force,omitempty"`
	LimitPrice            string                  `json:"limit_price,omitempty"`
	StopPrice             string                  `json:"stop_price,omitempty"`
	TrailingStopStep      string                  `json:"trailing_stop_step,omitempty"`
	TrailingType          string                  `json:"trailing_type,omitempty"`
	AccountTaxType        string                  `json:"account_tax_type,omitempty"`
	EventOutcome          string                  `json:"event_outcome,omitempty"`
	AlgoType              string                  `json:"algo_type,omitempty"`
	TargetVolPercent      string                  `json:"target_vol_percent,omitempty"`
	MaxTargetPercent      string                  `json:"max_target_percent,omitempty"`
	AlgoStartTime         string                  `json:"algo_start_time,omitempty"`
	AlgoEndTime           string                  `json:"algo_end_time,omitempty"`
	PositionIntent        string                  `json:"position_intent,omitempty"`
	MarginType            string                  `json:"margin_type,omitempty"`
	TradeID               string                  `json:"trade_id,omitempty"`
	CloseContracts        []ResponseCloseContract `json:"close_contracts,omitempty"`
	Legs                  []ResponseOrderLeg      `json:"legs,omitempty"`
	Commission            *Commission             `json:"commission,omitempty"`
	Fees                  []Fee                   `json:"fees,omitempty"`
}

// OrderHistory represents a combo order or single order with its child orders.
type OrderHistory struct {
	ClientOrderID      string       `json:"client_order_id,omitempty"`
	ClientComboOrderID string       `json:"client_combo_order_id,omitempty"`
	ComboType          string       `json:"combo_type,omitempty"`
	Orders             []NOrderItem `json:"orders,omitempty"`
}

// GetOrderDetail returns the details of a specific order.
//
// API: GET /trading/orders/get (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) GetOrderDetail(ctx context.Context, accountID, clientOrderID string) (*OrderHistory, error) {
	if accountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if clientOrderID == "" {
		return nil, &webull.ValidationError{Field: "client_order_id", Message: "required"}
	}
	query := map[string]string{
		"account_id":      accountID,
		"client_order_id": clientOrderID,
	}
	var resp OrderHistory
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/orders/get", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
