package streaming

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/webull-inc/webull-openapi-go-sdk/quotes"
	"github.com/webull-inc/webull-openapi-go-sdk/streaming/internal/quotespb"
)

// SubType identifies the type of streaming subscription data. The MQTT topic
// of a market-data message is its SubType.
type SubType string

const (
	SubTypeQuote         SubType = "quote"
	SubTypeSnapshot      SubType = "snapshot"
	SubTypeTick          SubType = "tick"
	SubTypeEventQuote    SubType = "event-quote"
	SubTypeEventSnapshot SubType = "event-snapshot"
	SubTypeEventTick     SubType = "event-tick"
	// SubTypeNotice carries server notices (e.g. permission preemption) as JSON.
	SubTypeNotice SubType = "notice"
)

// Decoder decodes MQTT message payloads into typed market data structs.
//
// Market-data payloads are protobuf messages; notices are JSON. The decoded values reuse the quotes
// package types returned by the HTTP API.
type Decoder struct{}

// NewDecoder creates a new payload decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// DecodeQuote decodes a quote (depth-of-book) payload. QuoteTime is the
// message timestamp (epoch milliseconds).
func (d *Decoder) DecodeQuote(payload []byte) (*quotes.Quote, error) {
	var m quotespb.Quote
	if err := proto.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("streaming: decode quote: %w", err)
	}
	b := m.GetBasic()
	return &quotes.Quote{
		Symbol:         b.GetSymbol(),
		InstrumentID:   b.GetInstrumentId(),
		QuoteTime:      json.Number(b.GetTimestamp()),
		TradingSession: b.GetTradingSession(),
		Asks:           askBids(m.GetAsks()),
		Bids:           askBids(m.GetBids()),
	}, nil
}

// DecodeSnapshot decodes a market snapshot payload.
func (d *Decoder) DecodeSnapshot(payload []byte) (*quotes.Snapshot, error) {
	var m quotespb.Snapshot
	if err := proto.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("streaming: decode snapshot: %w", err)
	}
	b := m.GetBasic()
	return &quotes.Snapshot{
		Symbol:         b.GetSymbol(),
		InstrumentID:   b.GetInstrumentId(),
		TradingSession: b.GetTradingSession(),
		LastTradeTime:  json.Number(m.GetTradeTime()),
		Price:          m.GetPrice(),
		Open:           m.GetOpen(),
		High:           m.GetHigh(),
		Low:            m.GetLow(),
		PreClose:       m.GetPreClose(),
		// The push message has no close field; close falls back to the
		// latest price.
		Close:                   m.GetPrice(),
		Volume:                  m.GetVolume(),
		Change:                  m.GetChange(),
		ChangeRatio:             m.GetChangeRatio(),
		ExtendHourLastTradeTime: json.Number(m.GetExtTradeTime()),
		ExtendHourLastPrice:     m.GetExtPrice(),
		ExtendHourHigh:          m.GetExtHigh(),
		ExtendHourLow:           m.GetExtLow(),
		ExtendHourVolume:        m.GetExtVolume(),
		ExtendHourChange:        m.GetExtChange(),
		ExtendHourChangeRatio:   m.GetExtChangeRatio(),
		OvnLastTradeTime:        json.Number(m.GetOvnTradeTime()),
		OvnPrice:                m.GetOvnPrice(),
		OvnHigh:                 m.GetOvnHigh(),
		OvnLow:                  m.GetOvnLow(),
		OvnVolume:               m.GetOvnVolume(),
		OvnChange:               m.GetOvnChange(),
		OvnChangeRatio:          m.GetOvnChangeRatio(),
	}, nil
}

// DecodeTick decodes a tick (trade) payload. Each message carries one trade.
func (d *Decoder) DecodeTick(payload []byte) (*quotes.Tick, error) {
	var m quotespb.Tick
	if err := proto.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("streaming: decode tick: %w", err)
	}
	b := m.GetBasic()
	return &quotes.Tick{
		Symbol:       b.GetSymbol(),
		InstrumentID: b.GetInstrumentId(),
		Result: []quotes.TickItem{{
			Time:           m.GetTime(),
			Price:          m.GetPrice(),
			Volume:         m.GetVolume(),
			Side:           m.GetSide(),
			TradingSession: b.GetTradingSession(),
		}},
	}, nil
}

// DecodeEventQuote decodes an event contract depth payload (yes/no bids).
// QuoteTime is the message timestamp (epoch milliseconds).
func (d *Decoder) DecodeEventQuote(payload []byte) (*quotes.EventDepth, error) {
	var m quotespb.EventQuote
	if err := proto.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("streaming: decode event-quote: %w", err)
	}
	b := m.GetBasic()
	return &quotes.EventDepth{
		Symbol:       b.GetSymbol(),
		InstrumentID: b.GetInstrumentId(),
		QuoteTime:    json.Number(b.GetTimestamp()),
		YesBids:      eventAskBids(m.GetYesBids()),
		NoBids:       eventAskBids(m.GetNoBids()),
	}, nil
}

// DecodeEventSnapshot decodes an event contract snapshot payload.
func (d *Decoder) DecodeEventSnapshot(payload []byte) (*quotes.EventSnapshot, error) {
	var m quotespb.EventSnapshot
	if err := proto.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("streaming: decode event-snapshot: %w", err)
	}
	b := m.GetBasic()
	return &quotes.EventSnapshot{
		Symbol:        b.GetSymbol(),
		InstrumentID:  b.GetInstrumentId(),
		Price:         m.GetPrice(),
		Volume:        m.GetVolume(),
		LastTradeTime: json.Number(m.GetLastTradeTime()),
		OpenInterest:  m.GetOpenInterest(),
		YesBid:        m.GetYesBid(),
		YesBidSize:    m.GetYesBidSize(),
		YesAsk:        m.GetYesAsk(),
		YesAskSize:    m.GetYesAskSize(),
		NoBid:         m.GetNoBid(),
		NoBidSize:     m.GetNoBidSize(),
		NoAsk:         m.GetNoAsk(),
		NoAskSize:     m.GetNoAskSize(),
	}, nil
}

// DecodeEventTick decodes an event contract tick payload. Each message
// carries one trade.
func (d *Decoder) DecodeEventTick(payload []byte) (*quotes.EventTick, error) {
	var m quotespb.EventTick
	if err := proto.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("streaming: decode event-tick: %w", err)
	}
	b := m.GetBasic()
	return &quotes.EventTick{
		Symbol:       b.GetSymbol(),
		InstrumentID: b.GetInstrumentId(),
		Result: []quotes.EventTickItem{{
			Time:     m.GetTime(),
			YesPrice: m.GetYesPrice(),
			NoPrice:  m.GetNoPrice(),
			Volume:   m.GetVolume(),
			Side:     m.GetSide(),
			TradeID:  m.GetTradeId(),
		}},
	}, nil
}

// DecodeNotice validates and returns a JSON notice payload.
func (d *Decoder) DecodeNotice(payload []byte) (json.RawMessage, error) {
	if !json.Valid(payload) {
		return nil, fmt.Errorf("streaming: decode notice: invalid JSON")
	}
	return json.RawMessage(payload), nil
}

// Decode decodes a payload based on the subscription type (the MQTT topic).
// Callers should type-assert the result based on subType.
func (d *Decoder) Decode(subType SubType, payload []byte) (any, error) {
	switch subType {
	case SubTypeQuote:
		return d.DecodeQuote(payload)
	case SubTypeSnapshot:
		return d.DecodeSnapshot(payload)
	case SubTypeTick:
		return d.DecodeTick(payload)
	case SubTypeEventQuote:
		return d.DecodeEventQuote(payload)
	case SubTypeEventSnapshot:
		return d.DecodeEventSnapshot(payload)
	case SubTypeEventTick:
		return d.DecodeEventTick(payload)
	case SubTypeNotice:
		return d.DecodeNotice(payload)
	default:
		return nil, fmt.Errorf("streaming: unknown sub_type: %s", subType)
	}
}

func askBids(in []*quotespb.AskBid) []quotes.AskBid {
	if len(in) == 0 {
		return nil
	}
	out := make([]quotes.AskBid, 0, len(in))
	for _, ab := range in {
		item := quotes.AskBid{Price: ab.GetPrice(), Size: ab.GetSize()}
		for _, o := range ab.GetOrder() {
			item.Order = append(item.Order, quotes.OrderInfo{MPID: o.GetMpid(), Size: o.GetSize()})
		}
		for _, br := range ab.GetBroker() {
			item.Broker = append(item.Broker, quotes.BrokerInfo{Bid: br.GetBid(), Name: br.GetName()})
		}
		out = append(out, item)
	}
	return out
}

func eventAskBids(in []*quotespb.EventAskBid) []quotes.EventAskBid {
	if len(in) == 0 {
		return nil
	}
	out := make([]quotes.EventAskBid, 0, len(in))
	for _, ab := range in {
		out = append(out, quotes.EventAskBid{Price: ab.GetPrice(), Size: ab.GetSize()})
	}
	return out
}
