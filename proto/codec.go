package proto

import (
	"fmt"

	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/mem"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/protoadapt"
)

// Marshaler is implemented by types that can marshal themselves to protobuf wire format.
type Marshaler interface {
	Marshal() ([]byte, error)
}

// Unmarshaler is implemented by types that can unmarshal protobuf wire format.
type Unmarshaler interface {
	Unmarshal([]byte) error
}

// EventsCodec extends the default proto codec to handle our hand-written
// SubscribeRequest/SubscribeResponse types. Use with grpc.ForceCodec per-call.
type EventsCodec struct{}

func (c EventsCodec) Marshal(v any) (mem.BufferSlice, error) {
	if m, ok := v.(Marshaler); ok {
		buf, err := m.Marshal()
		if err != nil {
			return nil, err
		}
		return mem.BufferSlice{mem.SliceBuffer(buf)}, nil
	}
	vv := messageV2Of(v)
	if vv == nil {
		return nil, fmt.Errorf("proto: failed to marshal, message is %T, want proto.Message", v)
	}
	buf, err := proto.Marshal(vv)
	if err != nil {
		return nil, err
	}
	return mem.BufferSlice{mem.SliceBuffer(buf)}, nil
}

func (c EventsCodec) Unmarshal(data mem.BufferSlice, v any) error {
	buf := data.MaterializeToBuffer(mem.DefaultBufferPool())
	defer buf.Free()
	raw := buf.ReadOnlyData()

	if m, ok := v.(Unmarshaler); ok {
		return m.Unmarshal(raw)
	}
	vv := messageV2Of(v)
	if vv == nil {
		return fmt.Errorf("proto: failed to unmarshal, message is %T, want proto.Message", v)
	}
	return proto.Unmarshal(raw, vv)
}

func messageV2Of(v any) proto.Message {
	switch v := v.(type) {
	case protoadapt.MessageV1:
		return protoadapt.MessageV2Of(v)
	case protoadapt.MessageV2:
		return v
	}
	return nil
}

func (c EventsCodec) Name() string { return "proto" }

// Codec returns the events codec for use with grpc.ForceCodecV2.
func Codec() encoding.CodecV2 { return EventsCodec{} }
