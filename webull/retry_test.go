package webull

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestDefaultRetryPolicy_ShouldRetry(t *testing.T) {
	policy := DefaultRetryPolicy(3)

	tests := []struct {
		name       string
		statusCode int
		attempt    int
		hasError   bool
		expected   bool
	}{
		{"500 should retry", 500, 1, false, true},
		{"502 should retry", 502, 1, false, true},
		{"503 should retry", 503, 1, false, true},
		{"504 should retry", 504, 1, false, true},
		{"400 should not retry", 400, 1, false, false},
		{"401 should not retry", 401, 1, false, false},
		{"404 should not retry", 404, 1, false, false},
		{"network error should retry", 0, 1, true, true},
		{"last allowed retry", 500, 3, false, true},
		{"max retries exceeded", 500, 4, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &RetryContext{
				Attempt: tt.attempt,
			}
			if tt.statusCode > 0 {
				ctx.Response = &http.Response{
					StatusCode: tt.statusCode,
				}
			}
			if tt.hasError {
				ctx.Error = &testError{}
			}

			result := policy.ShouldRetry(ctx)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestDefaultRetryCondition_MethodAware(t *testing.T) {
	dialErr := &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	readErr := &net.OpError{Op: "read", Err: errors.New("connection reset")}
	resp := func(code int) *http.Response { return &http.Response{StatusCode: code} }
	req := func(method string) *http.Request { return &http.Request{Method: method} }

	tests := []struct {
		name string
		cond DefaultRetryCondition
		ctx  *RetryContext
		want bool
	}{
		{"GET 503", DefaultRetryCondition{}, &RetryContext{Request: req("GET"), Response: resp(503)}, true},
		{"GET read error", DefaultRetryCondition{}, &RetryContext{Request: req("GET"), Error: readErr}, true},
		{"empty method is GET", DefaultRetryCondition{}, &RetryContext{Request: req(""), Response: resp(503)}, true},
		{"PUT 503", DefaultRetryCondition{}, &RetryContext{Request: req("PUT"), Response: resp(503)}, true},
		{"POST 503", DefaultRetryCondition{}, &RetryContext{Request: req("POST"), Response: resp(503)}, false},
		{"POST read error", DefaultRetryCondition{}, &RetryContext{Request: req("POST"), Error: readErr}, false},
		{"POST dial error", DefaultRetryCondition{}, &RetryContext{Request: req("POST"), Error: dialErr}, true},
		{"POST wrapped dial error", DefaultRetryCondition{}, &RetryContext{Request: req("POST"), Error: fmt.Errorf("x: %w", dialErr)}, true},
		{"POST 429", DefaultRetryCondition{}, &RetryContext{Request: req("POST"), Response: resp(429)}, true},
		{"POST 400", DefaultRetryCondition{}, &RetryContext{Request: req("POST"), Response: resp(400)}, false},
		{"POST 503 opt-in", DefaultRetryCondition{RetryNonIdempotent: true}, &RetryContext{Request: req("POST"), Response: resp(503)}, true},
		{"POST read error opt-in", DefaultRetryCondition{RetryNonIdempotent: true}, &RetryContext{Request: req("POST"), Error: readErr}, true},
		{"nil request is unrestricted", DefaultRetryCondition{}, &RetryContext{Response: resp(503)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cond.ShouldRetry(tt.ctx); got != tt.want {
				t.Errorf("ShouldRetry = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMaxRetryCondition(t *testing.T) {
	c := MaxRetryCondition{MaxRetries: 2}
	for attempt, want := range map[int]bool{1: true, 2: true, 3: false} {
		if got := c.ShouldRetry(&RetryContext{Attempt: attempt}); got != want {
			t.Errorf("attempt %d: ShouldRetry = %v, want %v", attempt, got, want)
		}
	}
}

func TestExponentialBackoff_NextRetryDelay(t *testing.T) {
	backoff := NewExponentialBackoff(time.Second, 10*time.Second)

	// Attempt is the number of attempts made so far: the first retry waits
	// the initial delay, then it doubles up to the cap.
	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{1, time.Second},
		{2, 2 * time.Second},
		{3, 4 * time.Second},
		{4, 8 * time.Second},
		{5, 10 * time.Second}, // capped at max
		{9, 10 * time.Second},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			if got := backoff.NextRetryDelay(&RetryContext{Attempt: tt.attempt}); got != tt.want {
				t.Errorf("attempt %d: delay = %v, want %v", tt.attempt, got, tt.want)
			}
		})
	}
}

func TestRetryAfterDelay(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	resp := func(code int, retryAfter string) *http.Response {
		h := http.Header{}
		if retryAfter != "" {
			h.Set("Retry-After", retryAfter)
		}
		return &http.Response{StatusCode: code, Header: h}
	}

	tests := []struct {
		name   string
		resp   *http.Response
		want   time.Duration
		wantOK bool
	}{
		{"seconds on 429", resp(429, "5"), 5 * time.Second, true},
		{"seconds on 503", resp(503, "2"), 2 * time.Second, true},
		{"http date", resp(429, now.Add(7*time.Second).Format(http.TimeFormat)), 7 * time.Second, true},
		{"past http date", resp(429, now.Add(-time.Hour).Format(http.TimeFormat)), 0, true},
		{"capped", resp(429, "3600"), maxRetryAfter, true},
		{"negative", resp(429, "-1"), 0, false},
		{"garbage", resp(429, "soon"), 0, false},
		{"missing header", resp(429, ""), 0, false},
		{"ignored on 500", resp(500, "5"), 0, false},
		{"nil response", nil, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := retryAfterDelay(tt.resp, now)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("retryAfterDelay = (%v, %v), want (%v, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestNeverRetryPolicy(t *testing.T) {
	policy := NeverRetryPolicy()

	ctx := &RetryContext{
		Attempt:  1,
		Response: &http.Response{StatusCode: 500},
		Error:    nil,
	}

	if policy.ShouldRetry(ctx) {
		t.Error("NeverRetryPolicy should always return false")
	}
}

// testError is a simple error type for testing
type testError struct{}

func (e *testError) Error() string { return "test error" }
