// Hand-written to match events.proto. Implements the minimal protobuf wire
// format encoding needed by the gRPC EventService client.

package proto

import (
	"fmt"

	"google.golang.org/protobuf/encoding/protowire"
)

// EventType mirrors the proto enum.
type EventType int32

const (
	EventType_SubscribeSuccess EventType = 0
	EventType_Ping             EventType = 1
	EventType_AuthError        EventType = 2
	EventType_NumOfConnExceed  EventType = 3
	EventType_SubscribeExpired EventType = 4
	// Trade event types.
	EventType_Order    EventType = 1024
	EventType_Position EventType = 1028
	EventType_Option   EventType = 1032
)

// SubscribeRequest is the request message for EventService.Subscribe.
type SubscribeRequest struct {
	SubscribeType uint32   `json:"subscribeType,omitempty"`
	Timestamp     int64    `json:"timestamp,omitempty"`
	ContentType   string   `json:"contentType,omitempty"`
	Payload       string   `json:"payload,omitempty"`
	Accounts      []string `json:"accounts,omitempty"`
}

// Marshal encodes the SubscribeRequest to protobuf wire format.
//
// The bytes are signed by the caller, so the encoding (field order and
// proto3 default-value omission) must stay stable.
func (r *SubscribeRequest) Marshal() ([]byte, error) {
	var buf []byte
	if r.SubscribeType != 0 {
		buf = protowire.AppendTag(buf, 1, protowire.VarintType)
		buf = protowire.AppendVarint(buf, uint64(r.SubscribeType))
	}
	if r.Timestamp != 0 {
		buf = protowire.AppendTag(buf, 2, protowire.VarintType)
		// int64 is encoded as its two's complement uint64, as protobuf does.
		buf = protowire.AppendVarint(buf, uint64(r.Timestamp)) // #nosec G115 -- protobuf int64 wire encoding
	}
	if r.ContentType != "" {
		buf = protowire.AppendTag(buf, 3, protowire.BytesType)
		buf = protowire.AppendString(buf, r.ContentType)
	}
	if r.Payload != "" {
		buf = protowire.AppendTag(buf, 4, protowire.BytesType)
		buf = protowire.AppendString(buf, r.Payload)
	}
	for _, a := range r.Accounts {
		buf = protowire.AppendTag(buf, 5, protowire.BytesType)
		buf = protowire.AppendString(buf, a)
	}
	return buf, nil
}

// SubscribeResponse is the response message from EventService.Subscribe.
type SubscribeResponse struct {
	EventType     EventType `json:"eventType,omitempty"`
	SubscribeType uint32    `json:"subscribeType,omitempty"`
	ContentType   string    `json:"contentType,omitempty"`
	Payload       string    `json:"payload,omitempty"`
	RequestId     string    `json:"requestId,omitempty"`
	Timestamp     int64     `json:"timestamp,omitempty"`
}

// Unmarshal decodes a SubscribeResponse from protobuf wire format.
//
// The input comes from the network, so every length is bounds-checked: a
// malformed frame yields an error instead of a panic. Unknown fields are
// skipped, as protobuf requires.
func (r *SubscribeResponse) Unmarshal(data []byte) error {
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeTag(data)
		if n < 0 {
			return fmt.Errorf("proto: invalid tag: %w", protowire.ParseError(n))
		}
		data = data[n:]

		switch {
		case num == 1 && typ == protowire.VarintType:
			v, n := protowire.ConsumeVarint(data)
			if n < 0 {
				return fmt.Errorf("proto: invalid eventType: %w", protowire.ParseError(n))
			}
			r.EventType = EventType(v) // #nosec G115 -- protobuf enum (int32) wire decoding
			data = data[n:]
		case num == 2 && typ == protowire.VarintType:
			v, n := protowire.ConsumeVarint(data)
			if n < 0 {
				return fmt.Errorf("proto: invalid subscribeType: %w", protowire.ParseError(n))
			}
			r.SubscribeType = uint32(v) // #nosec G115 -- protobuf uint32 wire decoding
			data = data[n:]
		case num == 6 && typ == protowire.VarintType:
			v, n := protowire.ConsumeVarint(data)
			if n < 0 {
				return fmt.Errorf("proto: invalid timestamp: %w", protowire.ParseError(n))
			}
			r.Timestamp = int64(v) // #nosec G115 -- protobuf int64 wire decoding
			data = data[n:]
		case (num == 3 || num == 4 || num == 5) && typ == protowire.BytesType:
			v, n := protowire.ConsumeString(data)
			if n < 0 {
				return fmt.Errorf("proto: invalid string field %d: %w", num, protowire.ParseError(n))
			}
			switch num {
			case 3:
				r.ContentType = v
			case 4:
				r.Payload = v
			case 5:
				r.RequestId = v
			}
			data = data[n:]
		default:
			n := protowire.ConsumeFieldValue(num, typ, data)
			if n < 0 {
				return fmt.Errorf("proto: invalid field %d: %w", num, protowire.ParseError(n))
			}
			data = data[n:]
		}
	}
	return nil
}
