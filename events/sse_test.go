package events

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func newTestSSEClient(t *testing.T, srv *httptest.Server, opts ...SSEOption) *SSEClient {
	t.Helper()
	host, portStr, err := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	port, _ := strconv.Atoi(portStr)

	api := webull.NewClient("key", "secret", webull.RegionUS)
	base := []SSEOption{WithSSEHost(host), WithSSEPort(port), WithSSETLS(false)}
	c, err := NewSSEClient(api, append(base, opts...)...)
	if err != nil {
		t.Fatalf("NewSSEClient: %v", err)
	}
	c.retryDelay = 10 * time.Millisecond
	return c
}

func flush(w http.ResponseWriter) {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func TestSSE_ReconnectsWhenStreamGoesIdle(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if requests.Add(1) == 1 {
			// First stream: one heartbeat, then silence.
			_, _ = w.Write([]byte(": heartbeat\n\n"))
			flush(w)
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte("event: authError\n\n")) // fatal: ends Subscribe
		flush(w)
	}))
	defer srv.Close()

	c := newTestSSEClient(t, srv, WithSSEReadTimeout(150*time.Millisecond))

	done := make(chan error, 1)
	go func() { done <- c.Subscribe(context.Background(), []string{"acct"}) }()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "authError") {
			t.Fatalf("Subscribe error = %v, want a fatal authError", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Subscribe did not reconnect after the stream went idle")
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("requests = %d, want 2 (idle stream rebuilt once)", got)
	}
}

func TestSSE_RetryCounterResetsAfterHealthyStream(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if requests.Add(1) <= 3 {
			// Healthy stream (a ping arrives), then the server drops it.
			_, _ = w.Write([]byte("event: ping\n\n"))
			flush(w)
			return
		}
		_, _ = w.Write([]byte("event: authError\n\n"))
		flush(w)
	}))
	defer srv.Close()

	// maxRetries=1 would give up after the second request if the counter were
	// cumulative.
	c := newTestSSEClient(t, srv, WithSSEMaxRetries(1))

	err := c.Subscribe(context.Background(), []string{"acct"})
	if err == nil || !strings.Contains(err.Error(), "authError") {
		t.Fatalf("Subscribe error = %v, want a fatal authError after 4 requests", err)
	}
	if got := requests.Load(); got != 4 {
		t.Errorf("requests = %d, want 4", got)
	}
}

func TestSSE_GivesUpAfterConsecutiveFailures(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := newTestSSEClient(t, srv, WithSSEMaxRetries(2))

	if err := c.Subscribe(context.Background(), []string{"acct"}); err == nil {
		t.Fatal("expected an error after exhausting retries")
	}
	// 1 initial request + 2 retries; no healthy frame ever arrived.
	if got := requests.Load(); got != 3 {
		t.Errorf("requests = %d, want 3", got)
	}
}

func TestSSE_NegotiatesHTTP2OverTLS(t *testing.T) {
	var proto atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proto.Store(int32(r.ProtoMajor))
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("event: authError\n\n")) // fatal: ends Subscribe
		flush(w)
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	host, portStr, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "https://"))
	port, _ := strconv.Atoi(portStr)
	api := webull.NewClient("key", "secret", webull.RegionUS)
	c, err := NewSSEClient(api, WithSSEHost(host), WithSSEPort(port))
	if err != nil {
		t.Fatalf("NewSSEClient: %v", err)
	}
	// Trust the test server's certificate.
	c.http.Transport.(*http.Transport).TLSClientConfig.RootCAs = srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs

	if err := c.Subscribe(context.Background(), []string{"acct"}); err == nil || !strings.Contains(err.Error(), "authError") {
		t.Fatalf("Subscribe error = %v, want a fatal authError", err)
	}
	if got := proto.Load(); got != 2 {
		t.Errorf("negotiated HTTP/%d, want HTTP/2", got)
	}
}

func TestSSE_UserCallbackPanicDoesNotStopSubscription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("event: event\ndata: {\"eventType\":1024,\"payload\":\"x\"}\n\n"))
		_, _ = w.Write([]byte("event: authError\n\n")) // fatal: ends Subscribe
		flush(w)
	}))
	defer srv.Close()

	c := newTestSSEClient(t, srv)
	var calls atomic.Int32
	c.OnEventsMessage(func(*SseSubscribeResponse) {
		calls.Add(1)
		panic("handler bug")
	})

	err := c.Subscribe(context.Background(), []string{"acct"})
	if err == nil || !strings.Contains(err.Error(), "authError") {
		t.Fatalf("Subscribe error = %v, want the fatal authError that follows the panicking event", err)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("handler calls = %d, want 1", got)
	}
}
