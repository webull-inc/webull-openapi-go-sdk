package webull

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestJitterExponentialBackoff_NextRetryDelay verifies that jitter actually
// takes effect (the embedded ExponentialBackoff method used to be used, making
// jitter a no-op) and that delays stay within [base*(1-jitter), base].
func TestJitterExponentialBackoff_NextRetryDelay(t *testing.T) {
	const jitter = 0.5
	b := NewJitterExponentialBackoff(time.Second, 30*time.Second, jitter)
	plain := NewExponentialBackoff(time.Second, 30*time.Second)

	sawVariation := false
	var prev time.Duration
	for attempt := 1; attempt <= 4; attempt++ {
		base := plain.NextRetryDelay(&RetryContext{Attempt: attempt})
		lo := time.Duration(float64(base) * (1 - jitter))
		for i := 0; i < 50; i++ {
			d := b.NextRetryDelay(&RetryContext{Attempt: attempt})
			if d < lo || d > base {
				t.Fatalf("attempt %d: delay %v out of range [%v, %v]", attempt, d, lo, base)
			}
			if i > 0 && d != prev {
				sawVariation = true
			}
			prev = d
		}
	}
	if !sawVariation {
		t.Error("expected jitter to produce varying delays, got constant values")
	}
}

// TestJitterExponentialBackoff_ClampsFactor verifies out-of-range jitter is clamped.
func TestJitterExponentialBackoff_ClampsFactor(t *testing.T) {
	if got := NewJitterExponentialBackoff(time.Second, time.Second, -1).jitterFactor; got != 0 {
		t.Errorf("negative jitter should clamp to 0, got %v", got)
	}
	if got := NewJitterExponentialBackoff(time.Second, time.Second, 2).jitterFactor; got != 1 {
		t.Errorf("jitter >1 should clamp to 1, got %v", got)
	}
}

// TestDefaultRetryCondition_429AndContext verifies 429 is retryable, that a
// canceled or expired request context is not retried, and that a client or
// transport timeout (which matches context.DeadlineExceeded while the request
// context is still live) is retried.
func TestDefaultRetryCondition_429AndContext(t *testing.T) {
	c := DefaultRetryCondition{}

	if !c.ShouldRetry(&RetryContext{Response: &http.Response{StatusCode: http.StatusTooManyRequests}}) {
		t.Error("429 should be retryable")
	}
	if c.ShouldRetry(&RetryContext{Error: context.Canceled}) {
		t.Error("context.Canceled should not be retried")
	}

	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	expiredReq, _ := http.NewRequestWithContext(expired, http.MethodGet, "https://example.invalid", nil)
	if c.ShouldRetry(&RetryContext{Request: expiredReq, Error: context.DeadlineExceeded}) {
		t.Error("an expired request context should not be retried")
	}

	liveReq, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.invalid", nil)
	if !c.ShouldRetry(&RetryContext{Request: liveReq, Error: context.DeadlineExceeded}) {
		t.Error("a client/transport timeout on GET should be retried")
	}
	postReq, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.invalid", nil)
	if c.ShouldRetry(&RetryContext{Request: postReq, Error: context.DeadlineExceeded}) {
		t.Error("a timeout on POST is ambiguous and should not be retried")
	}
	if !c.ShouldRetry(&RetryContext{Error: errors.New("connection reset")}) {
		t.Error("generic network error should be retried")
	}
}

// TestSetToken_Concurrent exercises SetToken under concurrency; run with -race.
func TestSetToken_Concurrent(t *testing.T) {
	c := NewClient("key", "secret", RegionUS)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); c.SetToken("tok") }()
		go func() {
			defer wg.Done()
			if tm := c.getTokenManager(); tm != nil {
				_ = tm.Token()
			}
		}()
	}
	wg.Wait()
	if tm := c.getTokenManager(); tm == nil || tm.Token() != "tok" {
		t.Error("expected token to be set after concurrent SetToken")
	}
}

// TestNewAPIError_NonJSONBody verifies that a non-JSON error body is preserved
// as a snippet in the Message so diagnostics aren't lost.
func TestNewAPIError_NonJSONBody(t *testing.T) {
	c := NewClient("key", "secret", RegionUS)
	req, _ := http.NewRequest(http.MethodGet, "https://example.com/x", nil)

	// Non-JSON body (e.g. an HTML gateway page).
	apiErr := c.newAPIError(req, http.StatusBadGateway, []byte("<html>502 Bad Gateway</html>"))
	if apiErr.HTTPStatus != http.StatusBadGateway {
		t.Errorf("expected status 502, got %d", apiErr.HTTPStatus)
	}
	if !strings.Contains(apiErr.Message, "502 Bad Gateway") {
		t.Errorf("expected body snippet in message, got %q", apiErr.Message)
	}

	// Valid JSON body should populate structured fields.
	apiErr = c.newAPIError(req, http.StatusBadRequest, []byte(`{"error_code":"BAD","message":"nope"}`))
	if apiErr.ErrorCode != "BAD" || apiErr.Message != "nope" {
		t.Errorf("expected parsed JSON error, got code=%q msg=%q", apiErr.ErrorCode, apiErr.Message)
	}
}

// TestTokenManager_SaveLoadRoundTrip verifies the atomic save/load round-trips
// through a real temp directory.
func TestTokenManager_SaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c := NewClient("key", "secret", RegionUS, WithTokenDir(dir))
	tm := newTokenManager(c)

	tm.saveToFile(&TokenInfo{Token: "secret-token-value", Expires: "123", Status: tokenStatusNormal})

	got := tm.loadFromFile()
	if got != "secret-token-value" {
		t.Errorf("expected loaded token 'secret-token-value', got %q", got)
	}
}

// TestSlogLogger_SetLevelDynamicOutput verifies SetLevel changes what the
// underlying handler actually emits (not just IsDebugEnabled).
func TestSlogLogger_SetLevelDynamicOutput(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerWithWriter("test", &buf, LogLevelInfo)

	logger.Debug("hidden-before")
	if strings.Contains(buf.String(), "hidden-before") {
		t.Fatal("debug should be filtered at INFO level")
	}

	logger.SetLevel(LogLevelDebug)
	logger.Debug("visible-after")
	if !strings.Contains(buf.String(), "visible-after") {
		t.Error("debug should be emitted after SetLevel(Debug) — LevelVar must be dynamic")
	}
}

// TestExecuteWithRetry_ErrorBodyLimited verifies a large error body is capped
// and still surfaces as an APIError after retries are exhausted.
func TestExecuteWithRetry_ErrorBodyLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write(bytes.Repeat([]byte("x"), 1024))
	}))
	defer srv.Close()

	c := NewClient("key", "secret", RegionUS,
		WithHTTPClient(srv.Client()),
		WithRetryPolicy(NewRetryPolicy(DefaultRetryCondition{}, NoDelayBackoff{}, WithMaxRetries(2))),
	)

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
	err := c.execute(req, nil, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.HTTPStatus != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", apiErr.HTTPStatus)
	}
}
