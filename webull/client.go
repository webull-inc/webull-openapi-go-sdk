package webull

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	sdkName = "WebullApiSDK"

	headerUserAgent    = "User-Agent"
	headerContentType  = "Content-Type"
	headerAcceptEnc    = "Accept-Encoding"
	headerAccessToken  = "x-access-token"
	headerClientSource = "x-webull-client-source"
	headerUserID       = "wb-user-id"

	defaultClientSource = "sdk"
	contentTypeJSON     = "application/json"

	// maxResponseBodySize caps how much of a response body is read, to prevent
	// OOM from a malicious or malfunctioning server. Applies to both success
	// and error responses.
	maxResponseBodySize = 50 * 1024 * 1024 // 50 MB
)

// Client is the Webull OpenAPI HTTP client. It handles request signing,
// 2FA token injection, and response parsing.
type Client struct {
	appKey    string
	appSecret string
	region    Region
	http      *http.Client
	endpoints *EndpointConfig
	userID    string
	userAgent string

	// tokenMu guards the tokenMgr pointer, which may be set concurrently by
	// Init and SetToken while request goroutines read it via setCommonHeaders.
	tokenMu sync.RWMutex
	// tokenMgr is set during Init when 2FA is enabled.
	tokenMgr *TokenManager
	// Token management options (passed to TokenManager).
	tokenDir     string
	pollInterval time.Duration
	pollTimeout  time.Duration

	// Runtime options for fine-grained HTTP client control.
	runtimeOpts *RuntimeOptions

	// Retry policy for automatic retry.
	retryPolicy *RetryPolicy

	// Logger for structured logging.
	logger LoggerWithError
	// loggerSet is true when the caller chose a logger via WithLogger or
	// WithLogLevel; components then log through it instead of their own
	// default named logger.
	loggerSet bool
}

// Option configures optional Client parameters.
type Option func(*Client)

// WithHTTPClient sets a custom *http.Client for all HTTP requests.
//
// WithHTTPClient and WithRuntimeOptions both replace the client's HTTP client,
// so when both are passed the one given last wins.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}

// WithUserID sets the user ID sent in the wb-user-id header.
func WithUserID(id string) Option {
	return func(c *Client) { c.userID = id }
}

// WithEndpoint overrides the built-in production host of the given API module
// (ModuleAPI, ModuleQuotes or ModuleEvents) for the client's region. Use it to
// point the client at any other gateway.
func WithEndpoint(module ApiModule, host string) Option {
	return func(c *Client) { c.endpoints.setOverride(module, host) }
}

// WithTokenDir sets the directory for 2FA token file storage.
func WithTokenDir(dir string) Option {
	return func(c *Client) { c.tokenDir = dir }
}

// WithPollInterval sets the polling interval for 2FA token verification.
func WithPollInterval(d time.Duration) Option {
	return func(c *Client) { c.pollInterval = d }
}

// WithPollTimeout sets the total timeout for 2FA token polling.
func WithPollTimeout(d time.Duration) Option {
	return func(c *Client) { c.pollTimeout = d }
}

// WithRuntimeOptions builds the client's HTTP client from the given runtime
// options (timeouts, connection pool, TLS, proxy). It replaces any client set
// with WithHTTPClient; when both are passed the one given last wins.
func WithRuntimeOptions(opts *RuntimeOptions) Option {
	return func(c *Client) {
		c.runtimeOpts = opts
		c.http = opts.BuildHTTPClient()
	}
}

// WithRetryPolicy sets the retry policy for automatic retry.
func WithRetryPolicy(policy *RetryPolicy) Option {
	return func(c *Client) { c.retryPolicy = policy }
}

// WithAutoRetry enables automatic retry with DefaultRetryPolicy: up to
// maxRetries retries after the first attempt, exponential backoff with jitter,
// on network errors (including client and transport timeouts), 429 and 5xx.
// A request whose context was canceled or expired is not retried.
// Non-idempotent requests such as POST are retried only when the request
// provably was not processed (connection dial failure, HTTP 429); see
// DefaultRetryCondition.
func WithAutoRetry(maxRetries int) Option {
	return func(c *Client) {
		c.retryPolicy = DefaultRetryPolicy(maxRetries)
	}
}

// WithLogger sets the logger for the client.
// Accepts any implementation of the Logger interface.
func WithLogger(logger Logger) Option {
	return func(c *Client) {
		c.logger = asLoggerWithError(logger)
		c.loggerSet = true
	}
}

// WithLogLevel sets the log level for the default logger.
func WithLogLevel(level LogLevel) Option {
	return func(c *Client) {
		c.logger = NewLoggerWithLevel("webull-sdk", level)
		c.loggerSet = true
	}
}

// NewClient creates a new Webull API client.
// appKey, appSecret, and region are required.
// Call Init(ctx) after creation to perform 2FA token initialization if needed.
func NewClient(appKey, appSecret string, region Region, opts ...Option) *Client {
	c := &Client{
		appKey:       appKey,
		appSecret:    appSecret,
		region:       region,
		http:         &http.Client{Timeout: 15 * time.Second},
		pollInterval: 5 * time.Second,
		pollTimeout:  300 * time.Second,
		runtimeOpts:  DefaultRuntimeOptions(),
		retryPolicy:  NeverRetryPolicy(),
		// The client's own HTTP logging is off unless the caller opts in via
		// WithLogger / WithLogLevel. Other components (token manager, event
		// streams, MQTT) log warnings and errors through NamedLogger.
		logger: asLoggerWithError(NopLogger()),
	}
	// EndpointConfig must exist before options run (WithEndpoint writes to it).
	c.endpoints = newEndpointConfig(region)
	for _, opt := range opts {
		opt(c)
	}
	c.userAgent = buildUserAgent()
	return c
}

// Region returns the client's configured region.
func (c *Client) Region() Region { return c.region }

// AppKey returns the client's app key. The streaming client uses it as the
// MQTT username.
func (c *Client) AppKey() string { return c.appKey }

// Init performs 2FA token initialization. Call this before making API requests
// if the account may have 2FA enabled. Safe to call even if 2FA is not enabled.
//
// The token is obtained once; the SDK does not
// refresh it in the background. When requests start failing with an
// authentication error (for example after the token expires), call Init again.
//
// When 2FA turns out to be disabled, a token previously set with SetToken is
// kept rather than cleared.
func (c *Client) Init(ctx context.Context) error {
	tm := newTokenManager(c)
	if err := tm.Init(ctx); err != nil {
		return err
	}
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if tm.Token() == "" && c.tokenMgr != nil {
		// 2FA disabled: keep the existing manager and any token set via
		// SetToken, including one set while Init was running.
		return nil
	}
	c.tokenMgr = tm
	return nil
}

// getTokenManager returns the current TokenManager under a read lock.
func (c *Client) getTokenManager() *TokenManager {
	c.tokenMu.RLock()
	defer c.tokenMu.RUnlock()
	return c.tokenMgr
}

// Host returns the resolved host for the given API module.
func (c *Client) Host(module ApiModule) string { return c.endpoints.Host(module) }

// DoGet sends a signed GET request with the default API version (v3) and
// decodes the JSON response into dst.
func (c *Client) DoGet(ctx context.Context, module ApiModule, path string, query map[string]string, dst any) error {
	return c.DoGetV(ctx, module, path, APIVersionV3, query, dst)
}

// DoGetV sends a signed GET request using the given x-version header value and
// decodes the JSON response into dst. Pass APIVersionV2 only for the few
// legacy-pagination endpoints; use APIVersionV3 otherwise.
func (c *Client) DoGetV(ctx context.Context, module ApiModule, path, version string, query map[string]string, dst any) error {
	host := c.endpoints.Host(module)
	if host == "" {
		return fmt.Errorf("webull: no endpoint for module %s in region %s", module, c.region)
	}

	u := "https://" + host + path
	if len(query) > 0 {
		values := url.Values{}
		for k, v := range query {
			values.Set(k, v)
		}
		u += "?" + values.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("webull: creating request: %w", err)
	}

	resign := func(r *http.Request) {
		headers := sign(signatureParams{
			appKey:    c.appKey,
			appSecret: c.appSecret,
			host:      host,
			path:      path,
			query:     query,
			version:   version,
		})
		for k, v := range headers {
			r.Header.Set(k, v)
		}
	}
	resign(req)
	c.setCommonHeaders(req)

	return c.execute(req, dst, resign)
}

// DoPost sends a signed POST request with a JSON body using the default API
// version (v3) and decodes the response into dst.
func (c *Client) DoPost(ctx context.Context, module ApiModule, path string, body any, dst any) error {
	return c.DoPostV(ctx, module, path, APIVersionV3, body, dst)
}

// DoPostV sends a signed POST request with a JSON body using the given
// x-version header value and decodes the response into dst.
func (c *Client) DoPostV(ctx context.Context, module ApiModule, path, version string, body any, dst any) error {
	host := c.endpoints.Host(module)
	if host == "" {
		return fmt.Errorf("webull: no endpoint for module %s in region %s", module, c.region)
	}

	bodyBytes, err := marshalJSON(body)
	if err != nil {
		return fmt.Errorf("webull: marshaling body: %w", err)
	}

	u := "https://" + host + path
	bodyReader := strings.NewReader(string(bodyBytes))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bodyReader)
	if err != nil {
		return fmt.Errorf("webull: creating request: %w", err)
	}
	// Set GetBody for retry support
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(string(bodyBytes))), nil
	}

	resign := func(r *http.Request) {
		headers := sign(signatureParams{
			appKey:    c.appKey,
			appSecret: c.appSecret,
			host:      host,
			path:      path,
			body:      bodyBytes,
			version:   version,
		})
		for k, v := range headers {
			r.Header.Set(k, v)
		}
	}
	resign(req)
	req.Header.Set(headerContentType, contentTypeJSON)
	c.setCommonHeaders(req)

	return c.execute(req, dst, resign)
}

func (c *Client) setCommonHeaders(req *http.Request) {
	req.Header.Set(headerUserAgent, c.userAgent)
	// Note: Don't set Accept-Encoding: gzip manually.
	// Go's http.Client automatically handles gzip encoding/decoding when
	// the Transport is not disabled. Setting it manually would require
	// us to handle decompression ourselves.
	// req.Header.Set(headerAcceptEnc, "gzip")
	req.Header.Set(headerClientSource, defaultClientSource)
	if c.userID != "" {
		req.Header.Set(headerUserID, c.userID)
	}
	if tm := c.getTokenManager(); tm != nil {
		if tok := tm.Token(); tok != "" {
			req.Header.Set(headerAccessToken, tok)
		}
	}
}

// newAPIError builds an APIError from a non-2xx response body. If the body is
// not valid JSON (e.g. an HTML gateway page), a truncated snippet is preserved
// in Message so callers retain some diagnostic context.
func (c *Client) newAPIError(req *http.Request, status int, body []byte) *APIError {
	apiErr := &APIError{HTTPStatus: status}
	if err := json.Unmarshal(body, apiErr); err != nil || (apiErr.ErrorCode == "" && apiErr.Message == "") {
		const maxSnippet = 512
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > maxSnippet {
			snippet = snippet[:maxSnippet] + "...(truncated)"
		}
		if snippet != "" {
			apiErr.Message = snippet
		}
	}
	c.logger.Warn("HTTP request returned error",
		"method", req.Method,
		"url", req.URL,
		"status", status,
		"error_code", apiErr.ErrorCode,
		"message", apiErr.Message,
	)
	return apiErr
}

// execute sends req. resign, if non-nil, re-applies the signature headers on
// the request before each retry so every attempt carries a fresh nonce and
// timestamp.
func (c *Client) execute(req *http.Request, dst any, resign func(*http.Request)) error {
	// Retries are driven only by the client's retry policy (WithRetryPolicy /
	// WithAutoRetry). The default NeverRetryPolicy performs a single attempt.
	if c.retryPolicy != nil {
		return c.executeWithRetry(req, dst, resign)
	}

	return c.executeOnce(req, dst)
}

// executeOnce executes a single HTTP request without retry.
func (c *Client) executeOnce(req *http.Request, dst any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.Error("HTTP request failed", "method", req.Method, "url", req.URL, "error", err)
		return fmt.Errorf("webull: sending request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodySize))
	if err != nil {
		return fmt.Errorf("webull: reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.newAPIError(req, resp.StatusCode, data)
	}

	if c.logger.IsDebugEnabled() {
		c.logger.Debug("HTTP request completed",
			"method", req.Method,
			"url", req.URL,
			"status", resp.StatusCode,
			"response_size", len(data),
		)
	}

	if dst != nil && len(data) > 0 {
		if err := json.Unmarshal(data, dst); err != nil {
			return fmt.Errorf("webull: decoding response: %w", err)
		}
	}
	return nil
}

// executeWithRetry executes an HTTP request with automatic retry.
func (c *Client) executeWithRetry(req *http.Request, dst any, resign func(*http.Request)) error {
	ctx := req.Context()

	var lastErr error
	var lastResp *http.Response

	retryCtx := &RetryContext{
		Request:   req,
		Attempt:   0,
		StartTime: time.Now(),
	}

	for {
		// Clone request for retry (body needs to be reset)
		var retryReq *http.Request
		if retryCtx.Attempt > 0 {
			var err error
			retryReq, err = cloneRequest(req)
			if err != nil {
				return fmt.Errorf("webull: cloning request: %w", err)
			}
			if resign != nil {
				resign(retryReq)
			}
		} else {
			retryReq = req
		}

		resp, err := c.http.Do(retryReq)
		retryCtx.Response = resp
		retryCtx.Error = err
		retryCtx.Attempt++

		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			// Close explicitly (not via defer) because this runs inside a loop.
			data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodySize))
			_ = resp.Body.Close()
			if readErr != nil {
				return fmt.Errorf("webull: reading response: %w", readErr)
			}
			if dst != nil && len(data) > 0 {
				if jsonErr := json.Unmarshal(data, dst); jsonErr != nil {
					return fmt.Errorf("webull: decoding response: %w", jsonErr)
				}
			}
			return nil
		}

		lastErr = err
		lastResp = resp

		// Check if we should retry
		if !c.retryPolicy.ShouldRetry(retryCtx) {
			break
		}

		// Calculate backoff delay, honoring the server's Retry-After if longer.
		delay := c.retryPolicy.NextRetryDelay(retryCtx)
		if resp != nil {
			if wait, ok := retryAfterDelay(resp, time.Now()); ok && wait > delay {
				delay = wait
			}
			// Release the connection before waiting: otherwise it stays held
			// during the backoff and leaks if ctx is canceled while waiting.
			drainAndClose(resp.Body)
		}
		// Retries are expected and recoverable: log at DEBUG so a retrying
		// request does not spam the log on every attempt.
		c.logger.Debug("retrying request",
			"method", req.Method,
			"url", req.URL,
			"attempt", retryCtx.Attempt,
			"delay", delay,
		)

		// Wait before retry
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}

	// All retries exhausted
	if lastResp != nil {
		data, _ := io.ReadAll(io.LimitReader(lastResp.Body, maxResponseBodySize))
		_ = lastResp.Body.Close()
		if lastResp.StatusCode < 200 || lastResp.StatusCode >= 300 {
			return c.newAPIError(req, lastResp.StatusCode, data)
		}
	}

	if lastErr != nil {
		return fmt.Errorf("webull: request failed after %d retries: %w", retryCtx.Attempt-1, lastErr)
	}

	return &RetriedFailedError{
		LastResponse: lastResp,
		LastError:    lastErr,
		Attempts:     retryCtx.Attempt,
	}
}

// cloneRequest creates a copy of an HTTP request for retry.
// It properly handles the request body by using GetBody if available.
func cloneRequest(orig *http.Request) (*http.Request, error) {
	req := orig.Clone(orig.Context())

	// Handle body for POST/PUT/PATCH requests
	// GetBody is set by http.NewRequest for common body types
	if orig.GetBody != nil {
		body, err := orig.GetBody()
		if err != nil {
			return nil, fmt.Errorf("webull: getting body for retry: %w", err)
		}
		req.Body = body
	}

	return req, nil
}

// SetToken sets the access token for 2FA authentication. It is safe to call
// concurrently with API requests.
func (c *Client) SetToken(token string) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if c.tokenMgr == nil {
		c.tokenMgr = newTokenManager(c)
	}
	c.tokenMgr.setToken(token)
}

// RuntimeOptions returns the runtime options of the client. They are applied
// to the HTTP client only when set with WithRuntimeOptions; otherwise the
// client uses a plain http.Client with a 15s timeout.
func (c *Client) RuntimeOptions() *RuntimeOptions {
	return c.runtimeOpts
}

// NamedLogger returns the logger a component of this client (token manager,
// event streams, MQTT, ...) should use. It is the logger configured with
// WithLogger / WithLogLevel; when none was configured it is the SDK's default
// named logger, which reports warnings and errors on stderr.
func (c *Client) NamedLogger(name string) LoggerWithError {
	if c.loggerSet {
		return c.logger
	}
	return GetLogger(name)
}

// GetLogger returns the client's Logger instance.
func (c *Client) GetLogger() Logger {
	return c.logger
}

func buildUserAgent() string {
	return fmt.Sprintf("%s/%s (%s; %s) Go/%s",
		sdkName,
		Version,
		runtime.GOOS,
		runtime.GOARCH,
		runtime.Version(),
	)
}
