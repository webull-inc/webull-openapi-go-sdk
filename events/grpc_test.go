package events

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/mem"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/webull-inc/webull-openapi-go-sdk/proto"
	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// testFrame is a server-side SubscribeResponse encoded with protowire.
type testFrame struct {
	eventType   proto.EventType
	contentType string
	payload     string
}

func (f *testFrame) encode() []byte {
	var b []byte
	if f.eventType != 0 {
		b = protowire.AppendTag(b, 1, protowire.VarintType)
		b = protowire.AppendVarint(b, uint64(f.eventType))
	}
	if f.contentType != "" {
		b = protowire.AppendTag(b, 3, protowire.BytesType)
		b = protowire.AppendString(b, f.contentType)
	}
	if f.payload != "" {
		b = protowire.AppendTag(b, 4, protowire.BytesType)
		b = protowire.AppendString(b, f.payload)
	}
	return b
}

// testCodec encodes testFrame and ignores incoming request bytes.
type testCodec struct{}

func (testCodec) Marshal(v any) (mem.BufferSlice, error) {
	f, ok := v.(*testFrame)
	if !ok {
		return nil, fmt.Errorf("testCodec: unexpected message %T", v)
	}
	return mem.BufferSlice{mem.SliceBuffer(f.encode())}, nil
}
func (testCodec) Unmarshal(mem.BufferSlice, any) error { return nil }
func (testCodec) Name() string                         { return "proto" }

type ignoredRequest struct{}

// startEventServer runs an in-process EventService. handler is called once per
// Subscribe attempt with the 1-based attempt number.
func startEventServer(t *testing.T, handler func(attempt int, s grpc.ServerStream) error) (host string, port int, attempts *atomic.Int32) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	attempts = &atomic.Int32{}
	srv := grpc.NewServer(grpc.ForceServerCodecV2(testCodec{}))
	srv.RegisterService(&grpc.ServiceDesc{
		ServiceName: "grpc.trade.event.EventService",
		HandlerType: (*any)(nil),
		Streams: []grpc.StreamDesc{{
			StreamName:    "Subscribe",
			ServerStreams: true,
			Handler: func(_ any, s grpc.ServerStream) error {
				if err := s.RecvMsg(&ignoredRequest{}); err != nil {
					return err
				}
				return handler(int(attempts.Add(1)), s)
			},
		}},
	}, struct{}{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	addr := lis.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port, attempts
}

func newTestGRPCClient(t *testing.T, host string, port, maxRetries int) *GRPCClient {
	t.Helper()
	api := webull.NewClient("key", "secret", webull.RegionUS)
	g, err := NewGRPCClient(api,
		WithGRPCHost(host),
		WithGRPCPort(port),
		WithGRPCTLS(false),
		WithGRPCRetries(maxRetries),
		WithGRPCRetryDelay(10*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewGRPCClient: %v", err)
	}
	t.Cleanup(func() { _ = g.Close() })
	return g
}

func send(s grpc.ServerStream, f *testFrame) error { return s.SendMsg(f) }

func dataFrame(account string) *testFrame {
	return &testFrame{
		contentType: "application/json",
		payload:     fmt.Sprintf(`{"account_id":%q}`, account),
	}
}

func waitEvent(t *testing.T, ch <-chan *TradeEvent) *TradeEvent {
	t.Helper()
	select {
	case ev, ok := <-ch:
		if !ok {
			t.Fatal("channel closed before an event arrived")
		}
		return ev
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for an event")
	}
	return nil
}

func waitClosed(t *testing.T, ch <-chan *TradeEvent) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for the channel to close")
		}
	}
}

func subscribe(t *testing.T, g *GRPCClient) (<-chan *TradeEvent, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ch, err := g.Subscribe(ctx, &SubscribeRequest{Accounts: []string{"acct"}})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	return ch, cancel
}

func TestGRPC_ReconnectsAfterServerClosesStream(t *testing.T) {
	host, port, attempts := startEventServer(t, func(attempt int, s grpc.ServerStream) error {
		if attempt == 1 {
			if err := send(s, &testFrame{eventType: proto.EventType_Ping}); err != nil {
				return err
			}
			return nil // graceful end of stream (client sees io.EOF)
		}
		if err := send(s, dataFrame("a1")); err != nil {
			return err
		}
		<-s.Context().Done()
		return nil
	})
	g := newTestGRPCClient(t, host, port, 3)
	ch, _ := subscribe(t, g)

	if ev := waitEvent(t, ch); ev.AccountID != "a1" {
		t.Errorf("AccountID = %q, want a1", ev.AccountID)
	}
	if got := attempts.Load(); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestGRPC_RetryCounterResetsAfterHealthyStream(t *testing.T) {
	// maxRetries=1 would stop after the second attempt if the counter were
	// cumulative. Every one of the first three streams is healthy (a ping
	// arrives) before the server drops it, so the counter must keep resetting.
	host, port, attempts := startEventServer(t, func(attempt int, s grpc.ServerStream) error {
		if attempt <= 3 {
			if err := send(s, &testFrame{eventType: proto.EventType_Ping}); err != nil {
				return err
			}
			return status.Error(codes.Unavailable, "dropped")
		}
		if err := send(s, dataFrame("a4")); err != nil {
			return err
		}
		<-s.Context().Done()
		return nil
	})
	g := newTestGRPCClient(t, host, port, 1)
	ch, _ := subscribe(t, g)

	if ev := waitEvent(t, ch); ev.AccountID != "a4" {
		t.Errorf("AccountID = %q, want a4", ev.AccountID)
	}
	if got := attempts.Load(); got != 4 {
		t.Errorf("attempts = %d, want 4", got)
	}
}

func TestGRPC_GivesUpAfterConsecutiveFailures(t *testing.T) {
	host, port, attempts := startEventServer(t, func(int, grpc.ServerStream) error {
		return status.Error(codes.Unavailable, "down")
	})
	g := newTestGRPCClient(t, host, port, 2)
	ch, _ := subscribe(t, g)

	waitClosed(t, ch)
	// 1 initial attempt + 2 retries; no frame ever arrived, so nothing resets.
	if got := attempts.Load(); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
}

func TestGRPC_AuthErrorIsNotRetried(t *testing.T) {
	host, port, attempts := startEventServer(t, func(_ int, s grpc.ServerStream) error {
		if err := send(s, &testFrame{eventType: proto.EventType_AuthError}); err != nil {
			return err
		}
		<-s.Context().Done()
		return nil
	})
	g := newTestGRPCClient(t, host, port, 5)
	ch, _ := subscribe(t, g)

	waitClosed(t, ch)
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1 (an auth error must not be retried)", got)
	}
}

func TestGRPC_NonRetryableStatusIsNotRetried(t *testing.T) {
	host, port, attempts := startEventServer(t, func(int, grpc.ServerStream) error {
		return status.Error(codes.Unauthenticated, "bad signature")
	})
	g := newTestGRPCClient(t, host, port, 5)
	ch, _ := subscribe(t, g)

	waitClosed(t, ch)
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}

func TestGRPC_ConnLimitIsRetried(t *testing.T) {
	host, port, attempts := startEventServer(t, func(attempt int, s grpc.ServerStream) error {
		if attempt == 1 {
			return send(s, &testFrame{eventType: proto.EventType_NumOfConnExceed})
		}
		if err := send(s, dataFrame("a2")); err != nil {
			return err
		}
		<-s.Context().Done()
		return nil
	})
	g := newTestGRPCClient(t, host, port, 3)
	ch, _ := subscribe(t, g)

	if ev := waitEvent(t, ch); ev.AccountID != "a2" {
		t.Errorf("AccountID = %q, want a2", ev.AccountID)
	}
	if got := attempts.Load(); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestGRPC_StopsWhenClientClosed(t *testing.T) {
	host, port, _ := startEventServer(t, func(_ int, s grpc.ServerStream) error {
		if err := send(s, &testFrame{eventType: proto.EventType_Ping}); err != nil {
			return err
		}
		<-s.Context().Done()
		return nil
	})
	g := newTestGRPCClient(t, host, port, 10)
	ch, _ := subscribe(t, g)

	time.Sleep(100 * time.Millisecond)
	if err := g.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	waitClosed(t, ch)
}

// Close must stop a subscription whose consumer stopped reading: the goroutine
// is blocked sending into a full channel and must not need the reader to make
// progress before it exits and closes the channel.
func TestGRPC_CloseStopsBlockedSubscription(t *testing.T) {
	const sent = 200 // well above the channel buffer
	host, port, _ := startEventServer(t, func(_ int, s grpc.ServerStream) error {
		for i := 0; i < sent; i++ {
			if err := send(s, dataFrame("a")); err != nil {
				return err
			}
		}
		<-s.Context().Done()
		return nil
	})
	g := newTestGRPCClient(t, host, port, 10)
	ch, _ := subscribe(t, g)

	// Wait until the buffer is full, i.e. the goroutine is blocked on send.
	deadline := time.Now().Add(5 * time.Second)
	for len(ch) < cap(ch) {
		if time.Now().After(deadline) {
			t.Fatalf("buffer did not fill: len=%d cap=%d", len(ch), cap(ch))
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := g.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Give the goroutine time to observe Close before anything is read.
	time.Sleep(200 * time.Millisecond)

	// If the goroutine exited on Close, only the buffered events remain. If it
	// was still blocked, draining would let it deliver at least one more.
	received := 0
	timeout := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				if received > cap(ch) {
					t.Fatalf("received %d events after Close, want at most %d buffered", received, cap(ch))
				}
				return
			}
			received++
		case <-timeout:
			t.Fatal("channel was not closed after Close")
		}
	}
}

func TestIsRetryableStreamError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"server closed stream", errStreamClosed, true},
		{"connection limit", errConnLimitExceeded, true},
		{"unavailable", fmt.Errorf("events: recv: %w", status.Error(codes.Unavailable, "x")), true},
		{"unknown", status.Error(codes.Unknown, "x"), true},
		{"internal", status.Error(codes.Internal, "x"), true},
		{"deadline exceeded", status.Error(codes.DeadlineExceeded, "x"), true},
		{"unauthenticated", status.Error(codes.Unauthenticated, "x"), false},
		{"permission denied", status.Error(codes.PermissionDenied, "x"), false},
		{"invalid argument", status.Error(codes.InvalidArgument, "x"), false},
		{"canceled", status.Error(codes.Canceled, "x"), false},
		{"fatal", &fatalError{msg: "auth"}, false},
		{"wrapped fatal", fmt.Errorf("w: %w", &fatalError{msg: "auth"}), false},
		{"plain error", errors.New("boom"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRetryableStreamError(tt.err); got != tt.want {
				t.Errorf("isRetryableStreamError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
