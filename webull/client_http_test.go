package webull

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient starts a TLS test server and returns a Client whose ModuleAPI
// endpoint points at it, so the real DoGet/DoPost code path (including
// signing and retry) is exercised end to end.
func newTestClient(t *testing.T, handler http.HandlerFunc, opts ...Option) *Client {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	base := []Option{
		WithHTTPClient(server.Client()),
		WithEndpoint(ModuleAPI, strings.TrimPrefix(server.URL, "https://")),
	}
	return NewClient("test-key", "test-secret", RegionUS, append(base, opts...)...)
}

// fastRetryPolicy retries on the default conditions with a negligible backoff.
func fastRetryPolicy(maxRetries int) *RetryPolicy {
	return fastRetryPolicyWith(DefaultRetryCondition{}, maxRetries)
}

func fastRetryPolicyWith(cond RetryCondition, maxRetries int) *RetryPolicy {
	return NewRetryPolicy(
		cond,
		NewJitterExponentialBackoff(time.Millisecond, 5*time.Millisecond, 0),
		WithMaxRetries(maxRetries),
	)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestDoGet_SendsSignedHeaders(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/test/success" {
			t.Errorf("path = %s, want /test/success", r.URL.Path)
		}
		for _, h := range []string{headerAppKey, headerSignature, headerNonce, headerTimestamp, headerUserAgent} {
			if r.Header.Get(h) == "" {
				t.Errorf("missing header %s", h)
			}
		}
		if got := r.Header.Get(headerAppKey); got != "test-key" {
			t.Errorf("%s = %q, want test-key", headerAppKey, got)
		}
		if got := r.Header.Get(headerVersion); got != APIVersionV3 {
			t.Errorf("%s = %q, want %s", headerVersion, got, APIVersionV3)
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "success"})
	})

	var result map[string]string
	if err := client.DoGet(context.Background(), ModuleAPI, "/test/success", nil, &result); err != nil {
		t.Fatalf("DoGet: %v", err)
	}
	if result["status"] != "success" {
		t.Errorf("status = %q, want success", result["status"])
	}
}

func TestDoGetV_UsesGivenVersion(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get(headerVersion); got != APIVersionV2 {
			t.Errorf("%s = %q, want %s", headerVersion, got, APIVersionV2)
		}
		writeJSON(w, http.StatusOK, map[string]string{})
	})

	if err := client.DoGetV(context.Background(), ModuleAPI, "/legacy", APIVersionV2, nil, nil); err != nil {
		t.Fatalf("DoGetV: %v", err)
	}
}

func TestDoGet_ErrorResponse(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error_code": "TEST_ERROR",
			"message":    "Test error occurred",
		})
	})

	err := client.DoGet(context.Background(), ModuleAPI, "/test/error", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T (%v), want *APIError", err, err)
	}
	if apiErr.HTTPStatus != http.StatusBadRequest {
		t.Errorf("HTTPStatus = %d, want 400", apiErr.HTTPStatus)
	}
	if apiErr.ErrorCode != "TEST_ERROR" {
		t.Errorf("ErrorCode = %q, want TEST_ERROR", apiErr.ErrorCode)
	}
}

func TestDoGet_QueryEncoding(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if got := q.Get("symbol"); got != "AAPL&TEST" {
			t.Errorf("symbol = %q, want AAPL&TEST", got)
		}
		if got := q.Get("interval"); got != "1d" {
			t.Errorf("interval = %q, want 1d", got)
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	query := map[string]string{"symbol": "AAPL&TEST", "interval": "1d"}
	if err := client.DoGet(context.Background(), ModuleAPI, "/test", query, nil); err != nil {
		t.Fatalf("DoGet: %v", err)
	}
}

func TestDoGet_NoEndpointForModule(t *testing.T) {
	client := NewClient("test-key", "test-secret", RegionUS)
	err := client.DoGet(context.Background(), ApiModule("unknown"), "/x", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no endpoint") {
		t.Fatalf("error = %v, want 'no endpoint' error", err)
	}
}

func TestDoGet_RetriesOnServerError(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if n := attempts.Add(1); n < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "success"})
	}, WithRetryPolicy(fastRetryPolicy(5)))

	var result map[string]string
	if err := client.DoGet(context.Background(), ModuleAPI, "/test", nil, &result); err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if got := attempts.Load(); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
	if result["status"] != "success" {
		t.Errorf("status = %q, want success", result["status"])
	}
}

func TestDoGet_HonorsRetryAfter(t *testing.T) {
	var (
		attempts atomic.Int32
		first    atomic.Int64
		second   atomic.Int64
	)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch attempts.Add(1) {
		case 1:
			first.Store(time.Now().UnixNano())
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			second.Store(time.Now().UnixNano())
			writeJSON(w, http.StatusOK, map[string]string{})
		}
	}, WithRetryPolicy(fastRetryPolicy(3))) // backoff is only a few ms

	if err := client.DoGet(context.Background(), ModuleAPI, "/test", nil, nil); err != nil {
		t.Fatalf("DoGet: %v", err)
	}
	if gap := time.Duration(second.Load() - first.Load()); gap < 900*time.Millisecond {
		t.Errorf("retry came after %v, want it to wait for Retry-After (~1s)", gap)
	}
}

func TestDoGet_CancelWhileWaitingToRetry(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}, WithRetryPolicy(NewRetryPolicy(
		DefaultRetryCondition{},
		NewFixedDelayBackoff(time.Minute),
		WithMaxRetries(3),
	)))

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := client.DoGet(ctx, ModuleAPI, "/test", nil, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context deadline exceeded", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("cancellation took %v, want it to abort the backoff wait", time.Since(start))
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}

// closeTracker wraps response bodies to record whether they were closed.
type closeTracker struct {
	base   http.RoundTripper
	opened atomic.Int32
	closed atomic.Int32
}

type trackedBody struct {
	io.ReadCloser
	t *closeTracker
}

func (b trackedBody) Close() error {
	b.t.closed.Add(1)
	return b.ReadCloser.Close()
}

func (c *closeTracker) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := c.base.RoundTrip(r)
	if err == nil {
		c.opened.Add(1)
		resp.Body = trackedBody{ReadCloser: resp.Body, t: c}
	}
	return resp, err
}

func TestDoGet_ClosesBodyWhenCancelledDuringBackoff(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	tracker := &closeTracker{base: server.Client().Transport}
	client := NewClient("test-key", "test-secret", RegionUS,
		WithHTTPClient(&http.Client{Transport: tracker}),
		WithEndpoint(ModuleAPI, strings.TrimPrefix(server.URL, "https://")),
		WithRetryPolicy(NewRetryPolicy(DefaultRetryCondition{}, NewFixedDelayBackoff(time.Minute), WithMaxRetries(3))),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := client.DoGet(ctx, ModuleAPI, "/test", nil, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context deadline exceeded", err)
	}
	if opened, closed := tracker.opened.Load(), tracker.closed.Load(); opened != 1 || closed != opened {
		t.Errorf("response bodies opened=%d closed=%d, want 1 opened and all closed", opened, closed)
	}
}

// newSlowFirstClient returns a client whose http.Client times out after 100ms
// and a server that stalls the first request past that timeout.
func newSlowFirstClient(t *testing.T, attempts *atomic.Int32) *Client {
	t.Helper()
	release := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"ok": "1"})
	}))
	// Cleanups run last-in first-out: unblock the stalled handler before
	// server.Close waits for it.
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })

	hc := server.Client()
	hc.Timeout = 100 * time.Millisecond
	return NewClient("test-key", "test-secret", RegionUS,
		WithHTTPClient(hc),
		WithEndpoint(ModuleAPI, strings.TrimPrefix(server.URL, "https://")),
		WithRetryPolicy(fastRetryPolicy(2)),
	)
}

func TestDoGet_RetriesClientTimeout(t *testing.T) {
	var attempts atomic.Int32
	client := newSlowFirstClient(t, &attempts)

	if err := client.DoGet(context.Background(), ModuleAPI, "/test", nil, nil); err != nil {
		t.Fatalf("a GET that timed out once should succeed on retry, got: %v", err)
	}
	if got := attempts.Load(); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestDoPost_DoesNotRetryClientTimeout(t *testing.T) {
	var attempts atomic.Int32
	client := newSlowFirstClient(t, &attempts)

	err := client.DoPost(context.Background(), ModuleAPI, "/test", map[string]string{"a": "b"}, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want a timeout error", err)
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1 (a POST timeout is ambiguous)", got)
	}
}

func TestDoGet_DoesNotRetryOnClientError(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error_code": "BAD"})
	}, WithRetryPolicy(fastRetryPolicy(5)))

	err := client.DoGet(context.Background(), ModuleAPI, "/test", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != http.StatusBadRequest {
		t.Fatalf("error = %v, want APIError with HTTP 400", err)
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}

func TestDoGet_RetryExhausted(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error_code": "UNAVAILABLE"})
	}, WithRetryPolicy(fastRetryPolicy(2)))

	err := client.DoGet(context.Background(), ModuleAPI, "/test", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != http.StatusServiceUnavailable {
		t.Fatalf("error = %v, want APIError with HTTP 503", err)
	}
	// WithMaxRetries(2) = 1 initial attempt + 2 retries.
	if got := attempts.Load(); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
}

func TestDoPost_SendsJSONBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get(headerContentType); got != contentTypeJSON {
			t.Errorf("Content-Type = %q, want %s", got, contentTypeJSON)
		}
		if r.Header.Get(headerSignature) == "" {
			t.Error("missing signature header")
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body["action"] != "buy" {
			t.Errorf("action = %v, want buy", body["action"])
		}
		writeJSON(w, http.StatusOK, map[string]string{"order_id": "12345", "status": "pending"})
	})

	order := map[string]any{"action": "buy", "symbol": "AAPL", "quantity": 100, "price": 150.5}
	var result map[string]string
	if err := client.DoPost(context.Background(), ModuleAPI, "/orders", order, &result); err != nil {
		t.Fatalf("DoPost: %v", err)
	}
	if result["order_id"] != "12345" || result["status"] != "pending" {
		t.Errorf("result = %v, want order_id=12345 status=pending", result)
	}
}

func TestDoPost_NotRetriedOnServerError(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}, WithRetryPolicy(fastRetryPolicy(5)))

	err := client.DoPost(context.Background(), ModuleAPI, "/orders", map[string]string{"action": "buy"}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != http.StatusServiceUnavailable {
		t.Fatalf("error = %v, want APIError with HTTP 503", err)
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1 (a 5xx on POST must not be retried by default)", got)
	}
}

func TestDoPost_RetriedOnRateLimit(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}, WithRetryPolicy(fastRetryPolicy(3)))

	if err := client.DoPost(context.Background(), ModuleAPI, "/orders", map[string]string{"a": "b"}, nil); err != nil {
		t.Fatalf("DoPost: %v", err)
	}
	if got := attempts.Load(); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestDoGet_ResignsEveryAttempt(t *testing.T) {
	var (
		attempts   atomic.Int32
		nonces     = make(chan string, 4)
		signatures = make(chan string, 4)
	)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		nonces <- r.Header.Get(headerNonce)
		signatures <- r.Header.Get(headerSignature)
		if attempts.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{})
	}, WithRetryPolicy(fastRetryPolicy(3)))

	if err := client.DoGet(context.Background(), ModuleAPI, "/test", nil, nil); err != nil {
		t.Fatalf("DoGet: %v", err)
	}
	close(nonces)
	close(signatures)

	seenNonce := map[string]bool{}
	for n := range nonces {
		if n == "" || seenNonce[n] {
			t.Errorf("nonce %q is empty or reused across attempts", n)
		}
		seenNonce[n] = true
	}
	seenSig := map[string]bool{}
	for s := range signatures {
		if s == "" || seenSig[s] {
			t.Errorf("signature %q is empty or reused across attempts", s)
		}
		seenSig[s] = true
	}
	if len(seenNonce) != 3 {
		t.Errorf("distinct nonces = %d, want 3", len(seenNonce))
	}
}

func TestDoPost_ReplaysBodyOnRetry(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"action":"buy"`) {
			t.Errorf("attempt body = %q, want it to contain the original payload", raw)
		}
		if attempts.Add(1) < 2 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}, WithRetryPolicy(fastRetryPolicyWith(DefaultRetryCondition{RetryNonIdempotent: true}, 3)))

	err := client.DoPost(context.Background(), ModuleAPI, "/orders", map[string]string{"action": "buy"}, nil)
	if err != nil {
		t.Fatalf("DoPost: %v", err)
	}
	if got := attempts.Load(); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}
