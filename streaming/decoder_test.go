package streaming

import (
	"encoding/hex"
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/webull-inc/webull-openapi-go-sdk/quotes"
	"github.com/webull-inc/webull-openapi-go-sdk/streaming/internal/quotespb"
)

func mustMarshal(t *testing.T, m proto.Message) []byte {
	t.Helper()
	b, err := proto.Marshal(m)
	if err != nil {
		t.Fatalf("proto.Marshal: %v", err)
	}
	return b
}

func basic() *quotespb.Basic {
	return &quotespb.Basic{Symbol: "AAPL", InstrumentId: "913256135", Timestamp: "1700000000123", TradingSession: "CORE"}
}

func TestDecodeSnapshot(t *testing.T) {
	payload := mustMarshal(t, &quotespb.Snapshot{
		Basic: basic(), TradeTime: "1700000000000", Price: "189.71", Open: "188.10",
		Volume: "1000", ExtPrice: "190.01", OvnPrice: "189.50",
	})
	v, err := NewDecoder().Decode(SubTypeSnapshot, payload)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	s := v.(*quotes.Snapshot)
	if s.Symbol != "AAPL" || s.InstrumentID != "913256135" || s.TradingSession != "CORE" {
		t.Errorf("basic fields = %+v", s)
	}
	if s.Price != "189.71" || s.Close != "189.71" || s.Open != "188.10" || s.Volume != "1000" {
		t.Errorf("price fields = %+v", s)
	}
	if s.LastTradeTime != "1700000000000" || s.ExtendHourLastPrice != "190.01" || s.OvnPrice != "189.50" {
		t.Errorf("session fields = %+v", s)
	}
}

func TestDecodeQuote(t *testing.T) {
	payload := mustMarshal(t, &quotespb.Quote{
		Basic: basic(),
		Asks: []*quotespb.AskBid{{
			Price: "189.72", Size: "100",
			Order:  []*quotespb.Order{{Mpid: "NSDQ", Size: "100"}},
			Broker: []*quotespb.Broker{{Bid: "1", Name: "B1"}},
		}},
		Bids: []*quotespb.AskBid{{Price: "189.70", Size: "200"}},
	})
	q, err := NewDecoder().DecodeQuote(payload)
	if err != nil {
		t.Fatalf("DecodeQuote: %v", err)
	}
	if q.QuoteTime != "1700000000123" || len(q.Asks) != 1 || len(q.Bids) != 1 {
		t.Fatalf("quote = %+v", q)
	}
	ask := q.Asks[0]
	if ask.Price != "189.72" || ask.Order[0].MPID != "NSDQ" || ask.Broker[0].Name != "B1" {
		t.Errorf("ask = %+v", ask)
	}
}

func TestDecodeTick(t *testing.T) {
	payload := mustMarshal(t, &quotespb.Tick{Basic: basic(), Time: "1700000000000", Price: "189.71", Volume: "5", Side: "B"})
	tick, err := NewDecoder().DecodeTick(payload)
	if err != nil {
		t.Fatalf("DecodeTick: %v", err)
	}
	if len(tick.Result) != 1 || tick.Result[0].Price != "189.71" || tick.Result[0].TradingSession != "CORE" {
		t.Errorf("tick = %+v", tick)
	}
}

// Event contract messages carry yes/no fields that the stock types do not
// have; they must survive decoding.
func TestDecodeEventMessages(t *testing.T) {
	d := NewDecoder()

	depth, err := d.DecodeEventQuote(mustMarshal(t, &quotespb.EventQuote{
		Basic:   basic(),
		YesBids: []*quotespb.EventAskBid{{Price: "0.55", Size: "10"}},
		NoBids:  []*quotespb.EventAskBid{{Price: "0.44", Size: "20"}},
	}))
	if err != nil {
		t.Fatalf("DecodeEventQuote: %v", err)
	}
	if len(depth.YesBids) != 1 || depth.YesBids[0].Price != "0.55" || depth.NoBids[0].Size != "20" {
		t.Errorf("event depth = %+v", depth)
	}

	tick, err := d.DecodeEventTick(mustMarshal(t, &quotespb.EventTick{
		Basic: basic(), YesPrice: "0.55", NoPrice: "0.45", Volume: "3", Side: "B", TradeId: "t1", Time: "1700000000000",
	}))
	if err != nil {
		t.Fatalf("DecodeEventTick: %v", err)
	}
	if r := tick.Result[0]; r.YesPrice != "0.55" || r.NoPrice != "0.45" || r.TradeID != "t1" {
		t.Errorf("event tick = %+v", tick)
	}

	snap, err := d.DecodeEventSnapshot(mustMarshal(t, &quotespb.EventSnapshot{
		Basic: basic(), Price: "0.55", YesBid: "0.54", NoAsk: "0.46", LastTradeTime: "1700000000000",
	}))
	if err != nil {
		t.Fatalf("DecodeEventSnapshot: %v", err)
	}
	if snap.YesBid != "0.54" || snap.NoAsk != "0.46" || snap.LastTradeTime != "1700000000000" {
		t.Errorf("event snapshot = %+v", snap)
	}
}

func TestDecodeNotice(t *testing.T) {
	d := NewDecoder()
	v, err := d.Decode(SubTypeNotice, []byte(`{"type":"1002","content":"preempted"}`))
	if err != nil {
		t.Fatalf("Decode notice: %v", err)
	}
	if string(v.(json.RawMessage)) != `{"type":"1002","content":"preempted"}` {
		t.Errorf("notice = %s", v)
	}
	if _, err := d.DecodeNotice([]byte("not json")); err == nil {
		t.Error("invalid JSON notice must return an error")
	}
}

func TestDecode_MalformedPayload(t *testing.T) {
	d := NewDecoder()
	bad := []byte{0x0a, 0xff, 0xff, 0xff, 0xff, 0x0f} // basic field with an impossible length
	for _, st := range []SubType{SubTypeQuote, SubTypeSnapshot, SubTypeTick, SubTypeEventQuote, SubTypeEventSnapshot, SubTypeEventTick} {
		if _, err := d.Decode(st, bad); err == nil {
			t.Errorf("%s: expected an error for a malformed payload", st)
		}
	}
	if _, err := d.Decode("unknown", nil); err == nil {
		t.Error("unknown sub type must return an error")
	}
}

// Golden payloads encoded by an independent (Python) protobuf implementation,
// so the Go schema is checked against the real wire format, not just itself.
func TestDecode_GoldenPayloads(t *testing.T) {
	d := NewDecoder()

	eventTick, _ := hex.DecodeString("0a150a044141504c1a0d313730303030303030303132331204302e35351a04302e34352201332a0142320274313a0d31373030303030303030303030")
	et, err := d.DecodeEventTick(eventTick)
	if err != nil {
		t.Fatalf("DecodeEventTick: %v", err)
	}
	if et.Symbol != "AAPL" || et.Result[0].YesPrice != "0.55" || et.Result[0].NoPrice != "0.45" ||
		et.Result[0].TradeID != "t1" || et.Result[0].Time != "1700000000000" {
		t.Errorf("event tick = %+v", et)
	}

	quote, _ := hex.DecodeString("0a060a044141504c121a0a063138392e373212033130301a0b0a044e5344511203313030")
	q, err := d.DecodeQuote(quote)
	if err != nil {
		t.Fatalf("DecodeQuote: %v", err)
	}
	if q.Symbol != "AAPL" || len(q.Asks) != 1 || q.Asks[0].Price != "189.72" || q.Asks[0].Order[0].MPID != "NSDQ" {
		t.Errorf("quote = %+v", q)
	}
}
