package quotes

import "encoding/json"

// Bar represents a single OHLCV candlestick bar.
type Bar struct {
	TradingSession string `json:"trading_session,omitempty"`
	Time           string `json:"time,omitempty"`
	Open           string `json:"open,omitempty"`
	Close          string `json:"close,omitempty"`
	High           string `json:"high,omitempty"`
	Low            string `json:"low,omitempty"`
	Volume         string `json:"volume,omitempty"`
}

// Snapshot represents a market data snapshot for a single instrument.
type Snapshot struct {
	Symbol                  string      `json:"symbol,omitempty"`
	InstrumentID            string      `json:"instrument_id,omitempty"`
	TradeTime               string      `json:"trade_time,omitempty"`
	LastTradeTime           json.Number `json:"last_trade_time,omitempty"`
	Price                   string      `json:"price,omitempty"`
	Open                    string      `json:"open,omitempty"`
	High                    string      `json:"high,omitempty"`
	Low                     string      `json:"low,omitempty"`
	PreClose                string      `json:"pre_close,omitempty"`
	Close                   string      `json:"close,omitempty"`
	Volume                  string      `json:"volume,omitempty"`
	Change                  string      `json:"change,omitempty"`
	ChangeRatio             string      `json:"change_ratio,omitempty"`
	TradingSession          string      `json:"trading_session,omitempty"`
	OpenInterest            string      `json:"open_interest,omitempty"`
	QuoteTime               json.Number `json:"quote_time,omitempty"`
	Bid                     string      `json:"bid,omitempty"`
	Ask                     string      `json:"ask,omitempty"`
	AskSize                 string      `json:"ask_size,omitempty"`
	BidSize                 string      `json:"bid_size,omitempty"`
	OvnLastTradeTime        json.Number `json:"ovn_last_trade_time,omitempty"`
	OvnPrice                string      `json:"ovn_price,omitempty"`
	OvnHigh                 string      `json:"ovn_high,omitempty"`
	OvnLow                  string      `json:"ovn_low,omitempty"`
	OvnVolume               string      `json:"ovn_volume,omitempty"`
	OvnChange               string      `json:"ovn_change,omitempty"`
	OvnChangeRatio          string      `json:"ovn_change_ratio,omitempty"`
	OvnBid                  string      `json:"ovn_bid,omitempty"`
	OvnAsk                  string      `json:"ovn_ask,omitempty"`
	OvnBidSize              string      `json:"ovn_bid_size,omitempty"`
	OvnAskSize              string      `json:"ovn_ask_size,omitempty"`
	ExtendHourLastTradeTime json.Number `json:"extend_hour_last_trade_time,omitempty"`
	ExtendHourLastPrice     string      `json:"extend_hour_last_price,omitempty"`
	ExtendHourHigh          string      `json:"extend_hour_high,omitempty"`
	ExtendHourLow           string      `json:"extend_hour_low,omitempty"`
	ExtendHourVolume        string      `json:"extend_hour_volume,omitempty"`
	ExtendHourChange        string      `json:"extend_hour_change,omitempty"`
	ExtendHourChangeRatio   string      `json:"extend_hour_change_ratio,omitempty"`
	SettleDate              string      `json:"settle_date,omitempty"`
	SettlePrice             string      `json:"settle_price,omitempty"`
}

// OrderInfo represents an order entry within a depth level.
type OrderInfo struct {
	MPID string `json:"mpid,omitempty"`
	Size string `json:"size,omitempty"`
}

// BrokerInfo represents a broker entry within a depth level.
type BrokerInfo struct {
	Bid  string `json:"bid,omitempty"`
	Name string `json:"name,omitempty"`
}

// AskBid represents a single price level in the order book.
type AskBid struct {
	Price  string       `json:"price,omitempty"`
	Size   string       `json:"size,omitempty"`
	Order  []OrderInfo  `json:"order,omitempty"`
	Broker []BrokerInfo `json:"broker,omitempty"`
}

// Quote represents a depth-of-book quote for a single instrument.
type Quote struct {
	Symbol         string      `json:"symbol,omitempty"`
	InstrumentID   string      `json:"instrument_id,omitempty"`
	QuoteTime      json.Number `json:"quote_time,omitempty"`
	TradingSession string      `json:"trading_session,omitempty"`
	Asks           []AskBid    `json:"asks,omitempty"`
	Bids           []AskBid    `json:"bids,omitempty"`
}

// TickItem represents a single tick (trade) entry.
type TickItem struct {
	Time           string `json:"time,omitempty"`
	Price          string `json:"price,omitempty"`
	Volume         string `json:"volume,omitempty"`
	Side           string `json:"side,omitempty"`
	TradingSession string `json:"trading_session,omitempty"`
}

// Tick represents tick data for a single instrument.
type Tick struct {
	Symbol       string     `json:"symbol,omitempty"`
	InstrumentID string     `json:"instrument_id,omitempty"`
	Result       []TickItem `json:"result,omitempty"`
}

// FootprintItem represents a single footprint bar entry.
type FootprintItem struct {
	Time           string            `json:"time,omitempty"`
	TradingSession string            `json:"trading_session,omitempty"`
	Total          string            `json:"total,omitempty"`
	Delta          string            `json:"delta,omitempty"`
	BuyTotal       string            `json:"buy_total,omitempty"`
	SellTotal      string            `json:"sell_total,omitempty"`
	BuyDetail      map[string]string `json:"buy_detail,omitempty"`
	SellDetail     map[string]string `json:"sell_detail,omitempty"`
}

// Footprint represents footprint data for a single instrument.
type Footprint struct {
	Symbol       string          `json:"symbol,omitempty"`
	InstrumentID string          `json:"instrument_id,omitempty"`
	Result       []FootprintItem `json:"result,omitempty"`
}

// NBar represents bar data for a single instrument (used by crypto, futures, etc.).
type NBar struct {
	Symbol       string `json:"symbol,omitempty"`
	InstrumentID string `json:"instrument_id,omitempty"`
	Result       []Bar  `json:"result,omitempty"`
}

// BatchBarResult represents bar data for a single symbol within a batch response.
type BatchBarResult struct {
	Symbol       string `json:"symbol,omitempty"`
	InstrumentID string `json:"instrument_id,omitempty"`
	Result       []Bar  `json:"result,omitempty"`
}

// BatchBarResponse is the response for batch bar queries.
type BatchBarResponse struct {
	Result []BatchBarResult `json:"result,omitempty"`
}

// NoiiBar represents NOII (Net Order Imbalance Indicator) bar data.
type NoiiBar struct {
	InstrumentID        string      `json:"instrument_id,omitempty"`
	Symbol              string      `json:"symbol,omitempty"`
	ImbalanceTime       json.Number `json:"imbalance_time,omitempty"`
	ImbalanceRefPrice   string      `json:"imbalance_ref_price,omitempty"`
	ImbalanceNearPrice  string      `json:"imbalance_near_price,omitempty"`
	ImbalanceFarPrice   string      `json:"imbalance_far_price,omitempty"`
	ImbalanceActionType string      `json:"imbalance_action_type,omitempty"`
}

// NoiiSnapshot represents NOII snapshot data.
type NoiiSnapshot struct {
	InstrumentID          string      `json:"instrument_id,omitempty"`
	Symbol                string      `json:"symbol,omitempty"`
	PairedShares          string      `json:"paired_shares,omitempty"`
	ImbalanceShares       string      `json:"imbalance_shares,omitempty"`
	ImbalanceSide         string      `json:"imbalance_side,omitempty"`
	ImbalanceRefPrice     string      `json:"imbalance_ref_price,omitempty"`
	ImbalanceNearPrice    string      `json:"imbalance_near_price,omitempty"`
	ImbalanceFarPrice     string      `json:"imbalance_far_price,omitempty"`
	ImbalanceActionType   string      `json:"imbalance_action_type,omitempty"`
	ImbalanceTime         json.Number `json:"imbalance_time,omitempty"`
	ImbalanceVarIndicator string      `json:"imbalance_var_indicator,omitempty"`
}
