package proto

import (
	"encoding/hex"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

// The marshaled request bytes are what gets signed, so the encoding is pinned.
func TestSubscribeRequest_MarshalGolden(t *testing.T) {
	req := &SubscribeRequest{SubscribeType: 7, Timestamp: 1700000000000, Accounts: []string{"a", "b"}}
	got, err := req.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	const want = "08071080d095ffbc312a01612a0162"
	if hex.EncodeToString(got) != want {
		t.Errorf("Marshal = %x, want %s", got, want)
	}
}

func TestSubscribeRequest_MarshalOmitsDefaults(t *testing.T) {
	got, _ := (&SubscribeRequest{}).Marshal()
	if len(got) != 0 {
		t.Errorf("Marshal of empty request = %x, want no bytes", got)
	}
}

func TestSubscribeResponse_Unmarshal(t *testing.T) {
	var b []byte
	b = protowire.AppendTag(b, 1, protowire.VarintType)
	b = protowire.AppendVarint(b, 1024)
	b = protowire.AppendTag(b, 2, protowire.VarintType)
	b = protowire.AppendVarint(b, 7)
	b = protowire.AppendTag(b, 3, protowire.BytesType)
	b = protowire.AppendString(b, "application/json")
	b = protowire.AppendTag(b, 4, protowire.BytesType)
	b = protowire.AppendString(b, `{"a":1}`)
	b = protowire.AppendTag(b, 5, protowire.BytesType)
	b = protowire.AppendString(b, "req-1")
	b = protowire.AppendTag(b, 6, protowire.VarintType)
	b = protowire.AppendVarint(b, 1700000000000)
	// Unknown fields of every wire type must be skipped.
	b = protowire.AppendTag(b, 9, protowire.Fixed64Type)
	b = protowire.AppendFixed64(b, 1)
	b = protowire.AppendTag(b, 10, protowire.Fixed32Type)
	b = protowire.AppendFixed32(b, 2)
	b = protowire.AppendTag(b, 11, protowire.BytesType)
	b = protowire.AppendString(b, "ignored")

	var r SubscribeResponse
	if err := r.Unmarshal(b); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	want := SubscribeResponse{
		EventType:     EventType_Order,
		SubscribeType: 7,
		ContentType:   "application/json",
		Payload:       `{"a":1}`,
		RequestId:     "req-1",
		Timestamp:     1700000000000,
	}
	if r != want {
		t.Errorf("decoded = %+v, want %+v", r, want)
	}
}

// Frames come from the network: malformed input must return an error, never panic.
func TestSubscribeResponse_UnmarshalMalformed(t *testing.T) {
	tests := map[string][]byte{
		"length longer than data":    {0x22, 0x7f, 'x'},
		"huge length":                {0x22, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f},
		"truncated varint value":     {0x08, 0x80},
		"truncated tag":              {0x80},
		"truncated fixed64":          {0x49, 0x01},
		"unknown bytes field length": {0x5a, 0x09, 'x'},
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			var r SubscribeResponse
			if err := r.Unmarshal(data); err == nil {
				t.Errorf("Unmarshal(%x) = nil error, want an error", data)
			}
		})
	}
}
