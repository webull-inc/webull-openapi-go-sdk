package quotes

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ============================================================================
// Event Snapshot
// ============================================================================

// EventSnapshotRequest holds parameters for GetEventSnapshots.
type EventSnapshotRequest struct {
	Symbols  string
	Category webull.Category
}

// EventSnapshot represents a market data snapshot for an event contract.
type EventSnapshot struct {
	Symbol        string      `json:"symbol,omitempty"`
	InstrumentID  string      `json:"instrument_id,omitempty"`
	Name          string      `json:"name,omitempty"`
	Price         string      `json:"price,omitempty"`
	Volume        string      `json:"volume,omitempty"`
	LastTradeTime json.Number `json:"last_trade_time,omitempty"`
	OpenInterest  string      `json:"open_interest,omitempty"`
	YesBid        string      `json:"yes_bid,omitempty"`
	YesBidSize    string      `json:"yes_bid_size,omitempty"`
	YesAsk        string      `json:"yes_ask,omitempty"`
	YesAskSize    string      `json:"yes_ask_size,omitempty"`
	NoBid         string      `json:"no_bid,omitempty"`
	NoBidSize     string      `json:"no_bid_size,omitempty"`
	NoAsk         string      `json:"no_ask,omitempty"`
	NoAskSize     string      `json:"no_ask_size,omitempty"`
}

// GetEventSnapshots returns market data snapshots for one or more event contracts.
//
// API: GET /market-data/event-contracts/snapshots/list (v3)
// Supported regions: US
func (s *Service) GetEventSnapshots(ctx context.Context, req EventSnapshotRequest) ([]EventSnapshot, error) {
	if req.Symbols == "" {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	query := map[string]string{
		"symbols": req.Symbols,
	}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	var snapshots []EventSnapshot
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/event-contracts/snapshots/list", query, &snapshots)
	if err != nil {
		return nil, err
	}
	return snapshots, nil
}

// ============================================================================
// Event Depth
// ============================================================================

// EventDepthRequest holds parameters for GetEventDepth.
type EventDepthRequest struct {
	Symbol   string
	Category webull.Category
	Depth    int
}

// EventAskBid represents a single price level in event contract order book.
type EventAskBid struct {
	Price string `json:"price,omitempty"`
	Size  string `json:"size,omitempty"`
}

// EventDepth represents depth-of-book data for an event contract.
type EventDepth struct {
	Symbol       string        `json:"symbol,omitempty"`
	InstrumentID string        `json:"instrument_id,omitempty"`
	QuoteTime    json.Number   `json:"quote_time,omitempty"`
	YesBids      []EventAskBid `json:"yes_bids,omitempty"`
	NoBids       []EventAskBid `json:"no_bids,omitempty"`
}

// GetEventDepth returns depth-of-book data for a single event contract.
//
// API: GET /market-data/event-contracts/depths/list (v3)
// Supported regions: US
func (s *Service) GetEventDepth(ctx context.Context, req EventDepthRequest) (*EventDepth, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	query := map[string]string{
		"symbol": req.Symbol,
	}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Depth > 0 {
		query["depth"] = fmt.Sprintf("%d", req.Depth)
	}
	var depth EventDepth
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/event-contracts/depths/list", query, &depth)
	if err != nil {
		return nil, err
	}
	return &depth, nil
}

// ============================================================================
// Event Tick
// ============================================================================

// EventTickRequest holds parameters for GetEventTicks.
type EventTickRequest struct {
	Symbol   string
	Category webull.Category
	Count    int
}

// EventTickItem represents a single tick entry for an event contract.
type EventTickItem struct {
	Time     string `json:"time,omitempty"`
	YesPrice string `json:"yes_price,omitempty"`
	NoPrice  string `json:"no_price,omitempty"`
	Volume   string `json:"volume,omitempty"`
	Side     string `json:"side,omitempty"`
	TradeID  string `json:"trade_id,omitempty"`
}

// EventTick represents tick data for an event contract.
type EventTick struct {
	Symbol       string          `json:"symbol,omitempty"`
	InstrumentID string          `json:"instrument_id,omitempty"`
	Result       []EventTickItem `json:"result,omitempty"`
}

// GetEventTicks returns tick-by-tick trade data for a single event contract.
//
// API: GET /market-data/event-contracts/ticks/list (v3)
// Supported regions: US
func (s *Service) GetEventTicks(ctx context.Context, req EventTickRequest) (*EventTick, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	query := map[string]string{
		"symbol": req.Symbol,
	}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Count > 0 {
		query["count"] = fmt.Sprintf("%d", req.Count)
	}
	var tick EventTick
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/event-contracts/ticks/list", query, &tick)
	if err != nil {
		return nil, err
	}
	return &tick, nil
}

// ============================================================================
// Event Bars
// ============================================================================

// EventBarsRequest holds parameters for GetEventBars.
type EventBarsRequest struct {
	Symbols          string
	Category         webull.Category
	Timespan         string
	Count            int
	RealTimeRequired bool
	// StartTime / EndTime bound the bar range as epoch-millisecond timestamps
	// (optional). Zero means not set.
	StartTime int64
	EndTime   int64
}

// EventBar represents a single OHLCV bar for an event contract.
type EventBar struct {
	Open   string `json:"open,omitempty"`
	Close  string `json:"close,omitempty"`
	High   string `json:"high,omitempty"`
	Low    string `json:"low,omitempty"`
	Volume string `json:"volume,omitempty"`
	Time   string `json:"time,omitempty"`
}

// EventBars represents bar data for an event contract.
type EventBars struct {
	Symbol       string     `json:"symbol,omitempty"`
	InstrumentID string     `json:"instrument_id,omitempty"`
	Result       []EventBar `json:"result,omitempty"`
}

// GetEventBars returns historical K-line bars for one or more event contracts.
//
// API: GET /market-data/event-contracts/bars/list (v3)
// Supported regions: US
func (s *Service) GetEventBars(ctx context.Context, req EventBarsRequest) ([]EventBars, error) {
	if req.Symbols == "" {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	if req.Timespan == "" {
		return nil, &webull.ValidationError{Field: "timespan", Message: "required"}
	}
	query := map[string]string{
		"symbols":  req.Symbols,
		"timespan": req.Timespan,
	}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Count > 0 {
		query["count"] = fmt.Sprintf("%d", req.Count)
	}
	if req.RealTimeRequired {
		query["real_time_required"] = "true"
	}
	if req.StartTime > 0 {
		query["start_time"] = fmt.Sprintf("%d", req.StartTime)
	}
	if req.EndTime > 0 {
		query["end_time"] = fmt.Sprintf("%d", req.EndTime)
	}
	var bars []EventBars
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/event-contracts/bars/list", query, &bars)
	if err != nil {
		return nil, err
	}
	return bars, nil
}
