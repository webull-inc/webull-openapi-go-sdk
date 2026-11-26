package events

import (
	"encoding/json"

	"github.com/webull-inc/webull-openapi-go-sdk/proto"
)

// SubscribeRequest holds the parameters for subscribing to trade events.
type SubscribeRequest struct {
	// SubscribeType is currently ignored: the gRPC transport always subscribes
	// with the bitmask 7 (Order|Position|Option), and the SSE transport does not
	// use this struct at all.
	SubscribeType string `json:"subscribe_type"`
	// Timestamp is an optional RFC3339 start time honored only by the gRPC
	// transport (it defaults to now when empty); the SSE transport ignores it.
	Timestamp string `json:"timestamp"`
	// Accounts is the list of account IDs to subscribe to (required).
	Accounts []string `json:"accounts"`
}

// Envelope mirrors the SubscribeResponse frame metadata that surrounds each
// trade event on the gRPC stream (and the SseSubscribeResponse on the SSE
// channel). Fields mirror the SubscribeResponse envelope:
// eventType, subscribeType, contentType, requestId, timestamp.
//
// EventType codes: 1024 = Order, 1028 = Position, 1032 = Option (plus the
// system codes 0-4: SubscribeSuccess/Ping/AuthError/NumOfConnExceed/
// SubscribeExpired).
type Envelope struct {
	EventType     proto.EventType `json:"event_type,omitempty"`
	SubscribeType uint32          `json:"subscribe_type,omitempty"`
	ContentType   string          `json:"content_type,omitempty"`
	RequestID     string          `json:"request_id,omitempty"`
	Timestamp     int64           `json:"timestamp,omitempty"`
}

// Well-known trade event type codes.
const (
	EventTypeOrder    = proto.EventType_Order
	EventTypePosition = proto.EventType_Position
	EventTypeOption   = proto.EventType_Option
)

// TradeEvent represents a single trade event received from the gRPC stream.
type TradeEvent struct {
	// Envelope holds the SubscribeResponse frame metadata.
	Envelope Envelope `json:"envelope,omitempty"`

	AccountID      string      `json:"account_id,omitempty"`
	RequestID      string      `json:"request_id,omitempty"` // payload-level request_id
	ClientOrderID  string      `json:"client_order_id,omitempty"`
	OrderID        string      `json:"order_id,omitempty"`
	ComboOrderID   string      `json:"combo_order_id,omitempty"`
	Status         string      `json:"status,omitempty"`
	OrderStatus    string      `json:"order_status,omitempty"`
	Symbol         string      `json:"symbol,omitempty"`
	InstrumentType string      `json:"instrument_type,omitempty"`
	Side           string      `json:"side,omitempty"`
	Quantity       string      `json:"quantity,omitempty"`
	FilledQuantity string      `json:"filled_quantity,omitempty"`
	Price          string      `json:"price,omitempty"`
	FilledPrice    string      `json:"filled_price,omitempty"`
	Timestamp      json.Number `json:"timestamp,omitempty"`
	Message        string      `json:"message,omitempty"`
	RawPayload     string      `json:"-"` // Raw JSON payload
}
