package events

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	mrand "math/rand/v2"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

const (
	sseDefaultPath          = "/subscribe/sse"
	sseDefaultSubscribeType = 7 // bitmask: subscribe order, position and option at once
	sseDefaultPort          = 443
	sseConnectTimeout       = 10 * time.Second
	// Server writes a heartbeat comment every ~20s; give up after two missed
	// heartbeats and let the retry loop rebuild the subscription.
	sseReadTimeout       = 45 * time.Second
	sseFixedRetryDelay   = 5 * time.Second
	sseThrottleBaseDelay = 5 * time.Second
	sseThrottleMaxDelay  = 60 * time.Second
	maxErrorBodyLength   = 512

	acceptEventStream   = "text/event-stream"
	nativeContentType   = "application/json"
	headerRequestID     = "x-request-id"
	headerNativeContent = "native-content-type"
)

// SSEClient subscribes to trade events over the SSE (text/event-stream) channel.
//
// It is a drop-in alternative to GRPCClient: callbacks, logging and the retry
// behavior keep the same shape, only the transport differs (HTTP/2 SSE instead
// of gRPC server streaming).
//
// Note: one app key can hold only one active subscription across the gRPC and
// SSE channels. While another subscription of the same app key is active, a new
// SSE subscribe is rejected (HTTP 429 before the stream, or a numOfConnExceed
// frame right after); both are retried with jittered backoff. authError and
// subscribeExpired are fatal and require client action.
type SSEClient struct {
	apiClient *webull.Client
	host      string
	port      int
	path      string
	subType   int
	tlsEnable bool

	connectTimeout time.Duration
	readTimeout    time.Duration
	maxRetries     int // <0 = unlimited
	retryDelay     time.Duration

	http *http.Client

	// Callbacks.
	onConnect       func(resp *SseSubscribeResponse)
	onEventsMessage func(resp *SseSubscribeResponse)
	onFatalError    func(resp *SseSubscribeResponse) bool
	onLog           func(level, msg string)

	mu      sync.Mutex
	subbing bool
}

// SSEOption configures optional SSEClient parameters.
type SSEOption func(*SSEClient)

// WithSSEHost overrides the events host (for example a custom gateway).
func WithSSEHost(host string) SSEOption { return func(c *SSEClient) { c.host = host } }

// WithSSEPort sets the SSE port (default 443).
func WithSSEPort(port int) SSEOption { return func(c *SSEClient) { c.port = port } }

// WithSSETLS toggles TLS (default true). When false, HTTP/2 cleartext is not
// negotiated and the client falls back to HTTP/1.1.
func WithSSETLS(enable bool) SSEOption { return func(c *SSEClient) { c.tlsEnable = enable } }

// WithSSESubscribeType overrides the subscribe bitmask (default 7).
func WithSSESubscribeType(t int) SSEOption { return func(c *SSEClient) { c.subType = t } }

// WithSSEMaxRetries caps reconnection attempts (<0 = unlimited, the default).
func WithSSEMaxRetries(n int) SSEOption { return func(c *SSEClient) { c.maxRetries = n } }

// WithSSEConnectTimeout sets the dial and TLS handshake timeout (default 10s).
func WithSSEConnectTimeout(d time.Duration) SSEOption {
	return func(c *SSEClient) { c.connectTimeout = d }
}

// WithSSEReadTimeout sets how long the stream may stay silent before it is
// considered dead and re-established (default 45s: the server sends a
// heartbeat about every 20s). A non-positive value disables the check.
func WithSSEReadTimeout(d time.Duration) SSEOption {
	return func(c *SSEClient) { c.readTimeout = d }
}

// OnConnect sets the callback invoked on a subscribeSuccess frame.
func (c *SSEClient) OnConnect(fn func(resp *SseSubscribeResponse)) { c.onConnect = fn }

// OnEventsMessage sets the callback invoked on each business event frame.
func (c *SSEClient) OnEventsMessage(fn func(resp *SseSubscribeResponse)) {
	c.onEventsMessage = fn
}

// OnFatalError sets the callback invoked on an authError or subscribeExpired
// frame. Return true to keep reconnecting with backoff (e.g. while a renewal
// is in flight); any other result stops the subscription.
func (c *SSEClient) OnFatalError(fn func(resp *SseSubscribeResponse) bool) {
	c.onFatalError = fn
}

// OnLog sets an optional logging hook.
func (c *SSEClient) OnLog(fn func(level, msg string)) { c.onLog = fn }

// NewSSEClient creates an SSE trade-events client bound to the given API client.
//
// No Init / 2FA token is required: like the gRPC channel, the request is
// signed with the app key and secret and carries no access token.
func NewSSEClient(apiClient *webull.Client, opts ...SSEOption) (*SSEClient, error) {
	c := &SSEClient{
		apiClient:      apiClient,
		port:           sseDefaultPort,
		path:           sseDefaultPath,
		subType:        sseDefaultSubscribeType,
		tlsEnable:      true,
		connectTimeout: sseConnectTimeout,
		readTimeout:    sseReadTimeout,
		maxRetries:     -1,
		retryDelay:     sseFixedRetryDelay,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.host == "" {
		c.host = apiClient.Host(webull.ModuleEvents)
	}
	if c.host == "" {
		return nil, fmt.Errorf("events: no endpoint for events module in region %s", apiClient.Region())
	}

	// HTTP/2 over TLS (ALPN); fall back to HTTP/1.1 when TLS is disabled.
	// Start from the client's runtime options so proxy, custom CAs, client
	// certificate and ignore-SSL settings apply to the event stream too.
	runtimeOpts := apiClient.RuntimeOptions()
	if runtimeOpts == nil {
		runtimeOpts = webull.DefaultRuntimeOptions()
	}
	transport := runtimeOpts.BuildTransport()
	transport.DialContext = (&net.Dialer{Timeout: c.connectTimeout, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = c.connectTimeout
	// The stream is long-lived: only the time to the first header is bounded.
	transport.ResponseHeaderTimeout = 0
	if c.readTimeout > 0 {
		// The server must start the stream (headers) within one read timeout.
		transport.ResponseHeaderTimeout = c.readTimeout
	}
	if c.tlsEnable {
		var protocols http.Protocols
		protocols.SetHTTP1(true)
		protocols.SetHTTP2(true)
		transport.Protocols = &protocols
	}
	c.http = &http.Client{Transport: transport}
	return c, nil
}

func (c *SSEClient) log(level, format string, args ...any) {
	if c.onLog != nil {
		c.onLog(level, fmt.Sprintf(format, args...))
	}
}

func (c *SSEClient) url() string {
	scheme := "https"
	if !c.tlsEnable {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s:%d%s", scheme, c.host, c.port, c.path)
}

// Subscribe subscribes the given accounts and blocks, reading events until the
// retry policy gives up or a fatal frame stops it. It returns the final error.
func (c *SSEClient) Subscribe(ctx context.Context, accounts []string) error {
	if len(accounts) == 0 {
		return &webull.ValidationError{Field: "accounts", Message: "required"}
	}
	c.mu.Lock()
	if c.subbing {
		c.mu.Unlock()
		return fmt.Errorf("events: already subscribed")
	}
	c.subbing = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.subbing = false
		c.mu.Unlock()
	}()

	c.log("INFO", "sse subscribe starting, url:%s, accounts:%v", c.url(), accounts)

	retries := 0
	for {
		fatal, status, established, err := c.streamOnce(ctx, accounts)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if established {
			// The stream was healthy: failures are counted from here again.
			retries = 0
		}

		throttled := false
		if fatal != nil {
			// numOfConnExceed shares the 429 throttling backoff; authError /
			// subscribeExpired are fatal unless OnFatalError says to retry.
			if fatal.EventType == sseEventTypeNumOfConnExceed {
				throttled = true
			} else if !c.handleFatal(fatal) {
				c.log("ERROR", "sse stopped due to fatal frame, event:%s payload:%s", fatal.Event, fatal.Payload)
				return fmt.Errorf("events: fatal %s: %s", fatal.Event, fatal.Payload)
			} else {
				throttled = true
			}
		} else {
			retry, t := retryDecision(status)
			if !retry {
				if err != nil {
					return err
				}
				return fmt.Errorf("events: subscribe failed, http status %d (not retryable)", status)
			}
			throttled = t
		}

		if c.maxRetries >= 0 && retries >= c.maxRetries {
			if err != nil {
				return err
			}
			return fmt.Errorf("events: gave up after %d retries", retries)
		}

		delay := c.retryDelay
		if throttled {
			delay = throttleDelay(retries)
		}
		c.log("DEBUG", "sse reconnect in %s (retry %d)", delay, retries+1)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		retries++
	}
}

// streamOnce performs one subscribe attempt. It returns a fatal frame (if the
// stream ended on authError/subscribeExpired/numOfConnExceed), the HTTP status
// (0 when the stream was established or on transport error), whether the
// stream delivered at least one healthy (non-error) frame, and an error.
func (c *SSEClient) streamOnce(ctx context.Context, accounts []string) (fatal *SseSubscribeResponse, status int, established bool, err error) {
	bodyBytes, headers := c.buildRequest(accounts)

	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, c.url(), strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, 0, false, fmt.Errorf("events: build request: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		c.log("WARN", "sse request error (will retry): %v", err)
		return nil, 0, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body := readErrorBody(resp.Body)
		c.log("WARN", "sse subscribe failed, http status:%d, error:%s", resp.StatusCode, body)
		return nil, resp.StatusCode, false, fmt.Errorf("events: http %d: %s", resp.StatusCode, body)
	}

	c.log("INFO", "sse stream established, url:%s, proto:%s", c.url(), resp.Proto)

	// Idle watchdog: cancel the request when nothing (not even a heartbeat)
	// arrives within readTimeout, so a dead connection is rebuilt instead of
	// blocking forever.
	var timedOut atomic.Bool
	var stream io.Reader = resp.Body
	if c.readTimeout > 0 {
		idle := time.AfterFunc(c.readTimeout, func() {
			timedOut.Store(true)
			cancel()
		})
		defer idle.Stop()
		stream = &idleResetReader{r: resp.Body, timer: idle, d: c.readTimeout}
	}

	scanErr := scanSSEFrames(stream, func(f sseFrame) bool {
		rsp, perr := parseSseResponse(f)
		if perr != nil {
			c.log("WARN", "sse decode frame error, skipping frame: %v (event=%s)", perr, f.event)
			return true
		}
		switch rsp.EventType {
		case sseEventTypeSubscribeSuccess:
			established = true
			c.log("INFO", "sse subscribe success")
			if c.onConnect != nil {
				c.safeCall("onConnect", func() { c.onConnect(rsp) })
			}
		case sseEventTypePing:
			established = true
			c.log("DEBUG", "sse ping")
		case sseEventTypeAuthError, sseEventTypeSubscribeExpired, sseEventTypeNumOfConnExceed:
			fatal = rsp
			return false // server closes the stream right after a fatal frame
		default:
			established = true
			if c.onEventsMessage != nil {
				c.safeCall("onEventsMessage", func() { c.onEventsMessage(rsp) })
			}
		}
		return true
	})
	if fatal != nil {
		return fatal, 0, established, nil
	}
	if timedOut.Load() {
		c.log("WARN", "sse stream idle for %s, reconnecting", c.readTimeout)
		return nil, 0, established, fmt.Errorf("events: sse stream idle for %s", c.readTimeout)
	}
	if scanErr != nil {
		c.log("WARN", "sse stream read error (will retry): %v", scanErr)
		return nil, 0, established, scanErr
	}
	c.log("WARN", "sse stream closed by server")
	return nil, 0, established, nil
}

// idleResetReader restarts the idle timer after every successful read.
type idleResetReader struct {
	r     io.Reader
	timer *time.Timer
	d     time.Duration
}

func (i *idleResetReader) Read(p []byte) (int, error) {
	n, err := i.r.Read(p)
	if n > 0 {
		i.timer.Reset(i.d)
	}
	return n, err
}

// buildRequest serializes the subscribe body and signs it. The signature covers
// the exact JSON body bytes, so the body is serialized once and reused.
func (c *SSEClient) buildRequest(accounts []string) ([]byte, map[string]string) {
	body := map[string]any{
		"subscribeType": c.subType,
		"timestamp":     time.Now().UnixMilli(),
		"accounts":      accounts,
	}
	bodyBytes, _ := json.Marshal(body)

	// Reuse the shared body-signing routine (signs raw body bytes with
	// HMAC-SHA256 + lowercase sha256 digest, no host) — identical to the SSE
	// standard signature scheme.
	headers := webull.SignGRPC(c.apiClient, c.host, bodyBytes)
	headers[headerRequestID] = newRequestID()
	headers[headerNativeContent] = nativeContentType
	headers["Accept"] = acceptEventStream
	headers["Content-Type"] = nativeContentType
	return bodyBytes, headers
}

// safeCall runs a user callback and recovers from a panic so one bad handler
// cannot terminate the subscription goroutine.
func (c *SSEClient) safeCall(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			c.log("ERROR", "panic in %s callback: %v", name, r)
		}
	}()
	fn()
}

func (c *SSEClient) handleFatal(resp *SseSubscribeResponse) bool {
	if c.onFatalError == nil {
		return false
	}
	return c.onFatalError(resp)
}

// retryDecision decides how to handle an SSE frame failure.
// status 0 means transport error or server-closed stream (retry, fixed delay).
func retryDecision(status int) (retry bool, throttled bool) {
	switch status {
	case 0:
		return true, false
	case http.StatusTooManyRequests: // 429
		return true, true
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true, false
	default: // 4xx request errors
		return false, false
	}
}

// throttleDelay returns a jittered exponential backoff bounded by the max.
func throttleDelay(attempt int) time.Duration {
	d := sseThrottleBaseDelay << uint(attempt)
	if d <= 0 || d > sseThrottleMaxDelay {
		d = sseThrottleMaxDelay
	}
	// Full jitter: random in [base, d].
	jitter := sseThrottleBaseDelay + time.Duration(randInt63n(int64(d-sseThrottleBaseDelay+1)))
	return jitter
}

func readErrorBody(r io.Reader) string {
	b, _ := io.ReadAll(io.LimitReader(r, maxErrorBodyLength))
	return string(b)
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func randInt63n(n int64) int64 {
	if n <= 0 {
		return 0
	}
	return mrand.Int64N(n) // #nosec G404 -- backoff jitter needs no cryptographic randomness
}
