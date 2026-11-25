package webull

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// maxRetryAfter caps how long a server-provided Retry-After can delay a retry.
	maxRetryAfter = 60 * time.Second
	// maxDrainBytes bounds how much of a discarded response body is read so the
	// connection can be reused.
	maxDrainBytes = 4 << 10
)

// RetryCondition determines whether a request should be retried.
type RetryCondition interface {
	ShouldRetry(ctx *RetryContext) bool
}

// BackoffStrategy calculates the delay before the next retry attempt.
type BackoffStrategy interface {
	NextRetryDelay(ctx *RetryContext) time.Duration
}

// RetryContext holds the context for retry decision making.
type RetryContext struct {
	Request      *http.Request
	Response     *http.Response
	Error        error
	Attempt      int
	StartTime    time.Time
	TotalRetries int
}

// RetryPolicy combines RetryCondition and BackoffStrategy.
type RetryPolicy struct {
	condition       RetryCondition
	backoffStrategy BackoffStrategy
	maxRetries      int
	logger          Logger
}

// RetryPolicyOption configures RetryPolicy parameters.
type RetryPolicyOption func(*RetryPolicy)

// NewRetryPolicy creates a new retry policy.
func NewRetryPolicy(condition RetryCondition, backoff BackoffStrategy, opts ...RetryPolicyOption) *RetryPolicy {
	p := &RetryPolicy{
		condition:       condition,
		backoffStrategy: backoff,
		maxRetries:      3,
		logger:          defaultLoggerInstance,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// WithMaxRetries sets the maximum number of retries after the initial attempt,
// so a request is sent at most n+1 times.
func WithMaxRetries(n int) RetryPolicyOption {
	return func(p *RetryPolicy) {
		p.maxRetries = n
	}
}

// WithRetryLogger sets the logger for retry policy.
func WithRetryLogger(logger Logger) RetryPolicyOption {
	return func(p *RetryPolicy) {
		p.logger = logger
	}
}

// ShouldRetry checks if the request should be retried.
// ctx.Attempt is the number of attempts made so far, so Attempt-1 retries have
// been used; another retry is allowed while that is below maxRetries.
func (p *RetryPolicy) ShouldRetry(ctx *RetryContext) bool {
	if ctx.Attempt > p.maxRetries {
		return false
	}
	return p.condition.ShouldRetry(ctx)
}

// NextRetryDelay calculates the delay before the next retry.
func (p *RetryPolicy) NextRetryDelay(ctx *RetryContext) time.Duration {
	return p.backoffStrategy.NextRetryDelay(ctx)
}

// Execute executes the given function with retry logic.
func (p *RetryPolicy) Execute(ctx context.Context, fn func() (*http.Response, error)) (*http.Response, error) {
	retryCtx := &RetryContext{
		Attempt:      0,
		StartTime:    time.Now(),
		TotalRetries: 0,
	}

	for {
		resp, err := fn()

		retryCtx.Response = resp
		retryCtx.Error = err
		retryCtx.Attempt++

		// Success
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		// Stop when the caller's context is done or the policy declines.
		if ctx.Err() != nil || !p.ShouldRetry(retryCtx) {
			return resp, err
		}

		// Calculate backoff delay
		delay := p.NextRetryDelay(retryCtx)
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		p.logger.Debug("retrying request",
			"attempt", retryCtx.Attempt,
			"delay", delay,
			"error", err,
			"status", status,
		)

		// Wait before retry
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}

		retryCtx.TotalRetries++
	}
}

// NeverRetryPolicy returns a policy that never retries.
func NeverRetryPolicy() *RetryPolicy {
	return NewRetryPolicy(NeverRetryCondition{}, NoDelayBackoff{})
}

// DefaultRetryPolicy returns the default retry policy: exponential backoff
// (1s..30s) with 50% jitter to avoid the thundering-herd problem, retrying on
// network errors (including timeouts), 429, and 5xx; see DefaultRetryCondition.
func DefaultRetryPolicy(maxRetries int) *RetryPolicy {
	return NewRetryPolicy(
		DefaultRetryCondition{},
		NewJitterExponentialBackoff(1*time.Second, 30*time.Second, 0.5),
		WithMaxRetries(maxRetries),
	)
}

// ---- Retry Conditions ----

// NeverRetryCondition always returns false.
type NeverRetryCondition struct{}

func (c NeverRetryCondition) ShouldRetry(ctx *RetryContext) bool {
	return false
}

// DefaultRetryCondition retries on network errors (including timeouts), 429
// and 5xx status codes.
//
// Timeouts raised by the HTTP client or transport (http.Client.Timeout, the
// connect, TLS handshake and response header timeouts) are network errors and
// are retried. A request whose own context was canceled or reached its
// deadline is never retried, because every further attempt would fail the
// same way.
//
// Requests with a non-idempotent method (POST, PATCH, ...) can change server
// state, e.g. placing an order, so a timeout or 5xx does not tell whether the
// first attempt took effect. For those methods only failures that prove the
// request was not processed are retried: connection dial errors and 429.
// Set RetryNonIdempotent to retry them on every retryable failure; only do
// that when the endpoint is idempotent (for example it carries a client order
// ID the server de-duplicates on).
type DefaultRetryCondition struct {
	// RetryNonIdempotent also retries non-idempotent methods on ambiguous
	// failures (network errors and timeouts after the request may have been
	// sent, 5xx).
	RetryNonIdempotent bool
}

func (c DefaultRetryCondition) ShouldRetry(ctx *RetryContext) bool {
	if ctx.Error != nil {
		// The caller gave up: retrying cannot succeed.
		if callerContextDone(ctx) || errors.Is(ctx.Error, context.Canceled) {
			return false
		}
		// Other errors are retryable network errors. This includes
		// http.Client.Timeout and ResponseHeaderTimeout errors, which match
		// context.DeadlineExceeded although the request context is still live.
		return c.methodAllows(ctx, isDialError(ctx.Error))
	}

	if ctx.Response != nil {
		status := ctx.Response.StatusCode
		// 429: the server rejected the request before processing it.
		if status == http.StatusTooManyRequests {
			return true
		}
		if status >= 500 && status < 600 {
			return c.methodAllows(ctx, false)
		}
	}
	return false
}

// methodAllows reports whether a retry is safe for the request's method.
// notProcessed means the failure proves the server did not process the request.
// A nil Request (generic RetryPolicy.Execute use) is not restricted.
func (c DefaultRetryCondition) methodAllows(ctx *RetryContext, notProcessed bool) bool {
	if c.RetryNonIdempotent || notProcessed || ctx.Request == nil {
		return true
	}
	return isIdempotentMethod(ctx.Request.Method)
}

// callerContextDone reports whether the request's own context has been
// canceled or has passed its deadline. It tells a caller-side cancellation
// apart from a client or transport timeout, which both match
// context.DeadlineExceeded.
func callerContextDone(ctx *RetryContext) bool {
	return ctx.Request != nil && ctx.Request.Context().Err() != nil
}

// isIdempotentMethod reports whether the HTTP method is idempotent per RFC 9110.
func isIdempotentMethod(method string) bool {
	switch method {
	case "", http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut,
		http.MethodDelete, http.MethodTrace:
		return true
	}
	return false
}

// isDialError reports whether err happened while establishing the connection,
// in which case the request was never sent.
func isDialError(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

// MaxRetryCondition limits the number of retries after the initial attempt.
type MaxRetryCondition struct {
	MaxRetries int
}

func (c MaxRetryCondition) ShouldRetry(ctx *RetryContext) bool {
	return ctx.Attempt <= c.MaxRetries
}

// AndRetryCondition combines multiple conditions with AND logic.
type AndRetryCondition struct {
	conditions []RetryCondition
}

func NewAndRetryCondition(conditions ...RetryCondition) *AndRetryCondition {
	return &AndRetryCondition{conditions: conditions}
}

func (c *AndRetryCondition) ShouldRetry(ctx *RetryContext) bool {
	for _, cond := range c.conditions {
		if !cond.ShouldRetry(ctx) {
			return false
		}
	}
	return true
}

// OrRetryCondition combines multiple conditions with OR logic.
type OrRetryCondition struct {
	conditions []RetryCondition
}

func NewOrRetryCondition(conditions ...RetryCondition) *OrRetryCondition {
	return &OrRetryCondition{conditions: conditions}
}

func (c *OrRetryCondition) ShouldRetry(ctx *RetryContext) bool {
	for _, cond := range c.conditions {
		if cond.ShouldRetry(ctx) {
			return true
		}
	}
	return false
}

// ---- Backoff Strategies ----

// NoDelayBackoff returns zero delay.
type NoDelayBackoff struct{}

func (b NoDelayBackoff) NextRetryDelay(ctx *RetryContext) time.Duration {
	return 0
}

// FixedDelayBackoff returns a fixed delay.
type FixedDelayBackoff struct {
	delay time.Duration
}

func NewFixedDelayBackoff(delay time.Duration) *FixedDelayBackoff {
	return &FixedDelayBackoff{delay: delay}
}

func (b *FixedDelayBackoff) NextRetryDelay(ctx *RetryContext) time.Duration {
	return b.delay
}

// ExponentialBackoff returns exponentially increasing delays.
type ExponentialBackoff struct {
	initialDelay time.Duration
	maxDelay     time.Duration
	multiplier   float64
}

func NewExponentialBackoff(initial, max time.Duration) *ExponentialBackoff {
	return &ExponentialBackoff{
		initialDelay: initial,
		maxDelay:     max,
		multiplier:   2.0,
	}
}

func (b *ExponentialBackoff) NextRetryDelay(ctx *RetryContext) time.Duration {
	// delay = initialDelay * (multiplier ^ (retry number - 1)), where
	// ctx.Attempt is the number of attempts made so far: after the first
	// failed attempt (Attempt=1) the delay is initialDelay.
	delay := b.initialDelay
	for i := 1; i < ctx.Attempt; i++ {
		delay = time.Duration(float64(delay) * b.multiplier)
		if delay > b.maxDelay {
			delay = b.maxDelay
			break
		}
	}
	return delay
}

// JitterExponentialBackoff adds random jitter to exponential backoff.
type JitterExponentialBackoff struct {
	*ExponentialBackoff
	jitterFactor float64
}

// NewJitterExponentialBackoff creates an exponential backoff with jitter.
// jitter is the fraction of the computed delay that is randomized, clamped to
// [0, 1]. For example jitter=0.5 means the returned delay is uniformly random
// in [base*0.5, base], where base is the exponential delay for the attempt.
func NewJitterExponentialBackoff(initial, max time.Duration, jitter float64) *JitterExponentialBackoff {
	if jitter < 0 {
		jitter = 0
	}
	if jitter > 1 {
		jitter = 1
	}
	return &JitterExponentialBackoff{
		ExponentialBackoff: NewExponentialBackoff(initial, max),
		jitterFactor:       jitter,
	}
}

// NextRetryDelay returns the exponential delay with jitter applied. It overrides
// the embedded ExponentialBackoff so the jitter actually takes effect.
func (b *JitterExponentialBackoff) NextRetryDelay(ctx *RetryContext) time.Duration {
	base := b.ExponentialBackoff.NextRetryDelay(ctx)
	if b.jitterFactor <= 0 || base <= 0 {
		return base
	}
	// Full-fraction jitter: keep (1-jitter)*base fixed, randomize the rest.
	jitterRange := float64(base) * b.jitterFactor
	fixed := float64(base) - jitterRange
	return time.Duration(fixed + rand.Float64()*jitterRange) // #nosec G404 -- jitter needs no cryptographic randomness
}

// retryAfterDelay returns the delay requested by a 429 or 503 response's
// Retry-After header (delta-seconds or HTTP-date), capped at maxRetryAfter.
func retryAfterDelay(resp *http.Response, now time.Time) (time.Duration, bool) {
	if resp == nil || (resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable) {
		return 0, false
	}
	v := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if v == "" {
		return 0, false
	}
	var d time.Duration
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0, false
		}
		d = time.Duration(secs) * time.Second
	} else if t, err := http.ParseTime(v); err == nil {
		d = t.Sub(now)
		if d < 0 {
			d = 0
		}
	} else {
		return 0, false
	}
	if d > maxRetryAfter {
		d = maxRetryAfter
	}
	return d, true
}

// drainAndClose discards a bounded amount of body and closes it.
func drainAndClose(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, maxDrainBytes))
	_ = body.Close()
}

// ---- Retryable Error ----

// RetriedFailedError indicates that all retry attempts have failed.
type RetriedFailedError struct {
	LastResponse *http.Response
	LastError    error
	Attempts     int
}

func (e *RetriedFailedError) Error() string {
	return fmt.Sprintf("retry failed after %d attempts: %v", e.Attempts, e.LastError)
}

func (e *RetriedFailedError) Unwrap() error {
	return e.LastError
}
