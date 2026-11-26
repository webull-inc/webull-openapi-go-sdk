package events

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/status"

	"github.com/webull-inc/webull-openapi-go-sdk/proto"
	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

const (
	defaultGRPCRetries    = 3
	defaultGRPCRetryDelay = 5 * time.Second
	defaultGRPCPort       = 443

	// Client keepalive pings detect half-open connections (e.g. a silent
	// network drop) that would otherwise leave the subscription hanging.
	// grpc-go clamps the interval to a 10s minimum.
	defaultGRPCKeepaliveTime    = 10 * time.Second
	defaultGRPCKeepaliveTimeout = 5 * time.Second
)

// errStreamClosed is returned when the server ends the stream without an error.
var errStreamClosed = errors.New("events: stream closed by server")

// errConnLimitExceeded is returned when the server reports that another
// subscription of the same app key is active. It is retried with backoff.
var errConnLimitExceeded = errors.New("events: connection limit exceeded")

// fatalError marks a failure that retrying cannot fix (bad credentials,
// expired subscription, ...).
type fatalError struct{ msg string }

func (e *fatalError) Error() string { return e.msg }

// GRPCClient manages a gRPC connection for trade event streaming.
type GRPCClient struct {
	apiClient  *webull.Client
	conn       *grpc.ClientConn
	stub       proto.EventServiceClient
	host       string
	port       int
	tlsEnable  bool
	maxRetries int
	retryDelay time.Duration

	keepaliveTime    time.Duration
	keepaliveTimeout time.Duration

	logger webull.LoggerWithError

	// closeCtx is canceled by Close so that every subscription goroutine
	// stops, even one blocked on sending to a channel nobody reads.
	closeCtx    context.Context
	closeCancel context.CancelFunc

	mu     sync.Mutex
	closed bool
}

// GRPCOption configures optional GRPCClient parameters.
type GRPCOption func(*GRPCClient)

// WithGRPCRetries sets the maximum number of consecutive reconnection attempts.
// The counter resets whenever a stream is established, so a long-running
// subscription survives any number of occasional disconnects.
func WithGRPCRetries(n int) GRPCOption {
	return func(g *GRPCClient) { g.maxRetries = n }
}

// WithGRPCRetryDelay sets the base delay between reconnection attempts; the
// delay grows linearly with the number of consecutive failures.
func WithGRPCRetryDelay(d time.Duration) GRPCOption {
	return func(g *GRPCClient) { g.retryDelay = d }
}

// WithGRPCHost overrides the events host (for example a custom gateway).
func WithGRPCHost(host string) GRPCOption {
	return func(g *GRPCClient) { g.host = host }
}

// WithGRPCPort sets the gRPC port (default 443).
func WithGRPCPort(port int) GRPCOption {
	return func(g *GRPCClient) { g.port = port }
}

// WithGRPCTLS toggles TLS (default true).
func WithGRPCTLS(enable bool) GRPCOption {
	return func(g *GRPCClient) { g.tlsEnable = enable }
}

// WithGRPCKeepalive sets the HTTP/2 keepalive ping interval and the time to
// wait for a ping acknowledgement before the connection is considered dead
// (defaults: 10s and 5s). A non-positive interval disables keepalive.
func WithGRPCKeepalive(interval, timeout time.Duration) GRPCOption {
	return func(g *GRPCClient) {
		g.keepaliveTime = interval
		g.keepaliveTimeout = timeout
	}
}

// NewGRPCClient creates a new gRPC client for trade event subscriptions.
//
// No Init / 2FA token is required: the gRPC request is signed with the app
// key and secret and carries no access token.
func NewGRPCClient(apiClient *webull.Client, opts ...GRPCOption) (*GRPCClient, error) {
	g := &GRPCClient{
		apiClient:        apiClient,
		port:             defaultGRPCPort,
		tlsEnable:        true,
		maxRetries:       defaultGRPCRetries,
		retryDelay:       defaultGRPCRetryDelay,
		keepaliveTime:    defaultGRPCKeepaliveTime,
		keepaliveTimeout: defaultGRPCKeepaliveTimeout,
		logger:           apiClient.NamedLogger("grpc-events"),
	}
	for _, opt := range opts {
		opt(g)
	}

	if g.host == "" {
		g.host = apiClient.Host(webull.ModuleEvents)
	}
	if g.host == "" {
		return nil, fmt.Errorf("events: no endpoint for events module in region %s", apiClient.Region())
	}

	target := fmt.Sprintf("%s:%d", g.host, g.port)
	var dialOpts []grpc.DialOption
	if g.tlsEnable {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(
			credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})))
	} else {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	if g.keepaliveTime > 0 {
		dialOpts = append(dialOpts, grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:    g.keepaliveTime,
			Timeout: g.keepaliveTimeout,
		}))
	}

	conn, err := grpc.NewClient(target, dialOpts...)
	if err != nil {
		g.logger.ErrorErr("gRPC dial failed", err, "target", target)
		return nil, fmt.Errorf("events: gRPC dial %s: %w", target, err)
	}
	g.conn = conn
	g.stub = proto.NewEventServiceClient(conn)
	g.closeCtx, g.closeCancel = context.WithCancel(context.Background())
	g.logger.Info("gRPC client created", "target", target)
	return g, nil
}

// Subscribe subscribes to trade events and returns a channel that receives events.
//
// The subscription is kept alive: when the stream drops, or the server closes
// it, the client reconnects with a linearly growing delay. It gives up after
// WithGRPCRetries consecutive failed attempts (the counter resets once a stream
// is established), or immediately on errors a retry cannot fix such as an
// authentication error. The channel is closed when the subscription ends, the
// context is canceled or the client is closed. Close also stops a
// subscription whose channel is no longer being read.
func (g *GRPCClient) Subscribe(ctx context.Context, req *SubscribeRequest) (<-chan *TradeEvent, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if len(req.Accounts) == 0 {
		g.logger.Warn("Subscribe called with no accounts")
		return nil, &webull.ValidationError{Field: "accounts", Message: "required"}
	}

	g.logger.Info("Starting event subscription",
		"accounts", req.Accounts,
		"max_retries", g.maxRetries)

	ch := make(chan *TradeEvent, 64)

	// Cancel the subscription when either the caller's context ends or Close
	// is called.
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(g.closeCtx, cancel)

	go func() {
		defer close(ch)
		defer cancel()
		defer stop()
		retries := 0
		for {
			established, err := g.streamEvents(ctx, req, ch)
			if ctx.Err() != nil || g.isClosed() {
				g.logger.Info("Event stream ended", "context_err", ctx.Err())
				return
			}
			if !isRetryableStreamError(err) {
				g.logger.ErrorErr("gRPC stream ended with a non-retryable error", err)
				return
			}
			if established {
				retries = 0
			}
			retries++
			if retries > g.maxRetries {
				g.logger.ErrorErr("gRPC stream ended after max retries", err, "retries", retries-1)
				return
			}
			delay := g.retryDelay * time.Duration(retries)
			g.logger.Warn("gRPC stream disconnected, reconnecting",
				"err", err,
				"retry", retries,
				"delay", delay)
			select {
			case <-ctx.Done():
				g.logger.Info("Event stream canceled by context")
				return
			case <-time.After(delay):
			}
		}
	}()

	return ch, nil
}

// isRetryableStreamError reports whether reconnecting can help.
func isRetryableStreamError(err error) bool {
	if err == nil {
		return true
	}
	var fatal *fatalError
	if errors.As(err, &fatal) {
		return false
	}
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.Unavailable, codes.Unknown, codes.Internal, codes.DeadlineExceeded:
			return true
		}
		// Unauthenticated, PermissionDenied, InvalidArgument, Canceled, ...
		return false
	}
	return true
}

func (g *GRPCClient) isClosed() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.closed
}

// streamEvents runs one subscription attempt. established reports whether the
// server delivered at least one non-error frame, i.e. the stream was healthy.
func (g *GRPCClient) streamEvents(ctx context.Context, req *SubscribeRequest, ch chan<- *TradeEvent) (established bool, err error) {
	// Build the protobuf request.
	// subscribeType is a bitmask of event categories: 7 (= 1|2|4) subscribes
	// to all trade event types.
	const subscribeType = uint32(7)
	ts, _ := time.Parse(time.RFC3339, req.Timestamp)
	if ts.IsZero() {
		ts = time.Now()
	}
	protoReq := &proto.SubscribeRequest{
		SubscribeType: subscribeType,
		Timestamp:     ts.UnixMilli(),
		Accounts:      req.Accounts,
	}

	// Serialize for signing.
	reqBytes, err := protoReq.Marshal()
	if err != nil {
		g.logger.ErrorErr("Failed to marshal request", err)
		return false, &fatalError{msg: fmt.Sprintf("events: marshal request: %v", err)}
	}

	// Build the signature as PerRPCCredentials.
	signHeaders := webull.SignGRPC(g.apiClient, g.host, reqBytes)
	creds := &signatureCredentials{headers: signHeaders, requireTLS: g.tlsEnable}

	// A stream-scoped context releases the RPC whenever this attempt ends,
	// including on fatal frames where the server keeps the stream open.
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Open the server-streaming RPC with per-call credentials.
	stream, err := g.stub.Subscribe(streamCtx, protoReq, grpc.PerRPCCredentials(creds))
	if err != nil {
		g.logger.ErrorErr("Subscribe RPC failed", err)
		return false, fmt.Errorf("events: subscribe RPC: %w", err)
	}

	g.logger.Info("gRPC event stream opened",
		"subscribe_type", subscribeType,
		"accounts", req.Accounts)

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			g.logger.Warn("gRPC stream closed by server")
			return established, errStreamClosed
		}
		if err != nil {
			g.logger.ErrorErr("gRPC stream receive error", err)
			return established, fmt.Errorf("events: recv: %w", err)
		}

		switch resp.EventType {
		case proto.EventType_AuthError, proto.EventType_NumOfConnExceed, proto.EventType_SubscribeExpired:
			// Error frames do not count as a healthy stream.
		default:
			established = true
		}

		// Handle system event types.
		// Note: eventType=0 (SubscribeSuccess) is also the proto default when
		// the field is absent. Distinguish by checking for payload/requestId.
		switch resp.EventType {
		case proto.EventType_SubscribeSuccess:
			if resp.Payload == "" && resp.RequestId == "" {
				g.logger.Info("Event subscription confirmed")
				continue
			}
			// Has payload — treat as data frame (server omitted eventType field).
		case proto.EventType_Ping:
			g.logger.Debug("Received ping from server")
			continue
		case proto.EventType_AuthError:
			g.logger.Error("Received authentication error from server")
			return established, &fatalError{msg: "events: authentication error"}
		case proto.EventType_NumOfConnExceed:
			g.logger.Error("Connection limit exceeded")
			return established, errConnLimitExceeded
		case proto.EventType_SubscribeExpired:
			g.logger.Error("Subscription expired")
			return established, &fatalError{msg: "events: subscription expired"}
		}

		// Parse the payload as a trade event.
		if resp.Payload == "" {
			continue
		}

		// Envelope metadata from the SubscribeResponse frame.
		envelope := Envelope{
			EventType:     resp.EventType,
			SubscribeType: resp.SubscribeType,
			ContentType:   resp.ContentType,
			RequestID:     resp.RequestId,
			Timestamp:     resp.Timestamp,
		}

		var event TradeEvent
		switch resp.ContentType {
		case "application/json":
			if err := json.Unmarshal([]byte(resp.Payload), &event); err != nil {
				g.logger.Warn("Failed to parse JSON event payload", "err", err, "payload_size", len(resp.Payload))
				continue
			}
			event.RawPayload = resp.Payload
			event.Envelope = envelope
			if g.logger.IsDebugEnabled() {
				g.logger.Debug("Received trade event", "event_type", int64(event.Envelope.EventType), "account", event.AccountID)
			}
		default:
			// text/plain or other — wrap raw payload.
			event.Envelope = envelope
			event.Timestamp = json.Number(fmt.Sprintf("%d", resp.Timestamp))
			event.Message = resp.Payload
			event.RawPayload = resp.Payload
			if g.logger.IsDebugEnabled() {
				g.logger.Debug("Received text event", "event_type", int64(resp.EventType))
			}
		}

		select {
		case ch <- &event:
		case <-ctx.Done():
			return established, ctx.Err()
		}
	}
}

// Close disconnects the gRPC client and releases resources.
func (g *GRPCClient) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	g.closed = true
	if g.closeCancel != nil {
		g.closeCancel()
	}
	if g.conn != nil {
		return g.conn.Close()
	}
	return nil
}

// signatureCredentials implements grpc.PerRPCCredentials.
// Behavior matches the gRPC call-credentials contract: attach signature headers per call.
type signatureCredentials struct {
	headers    map[string]string
	requireTLS bool
}

func (s *signatureCredentials) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	return s.headers, nil
}

func (s *signatureCredentials) RequireTransportSecurity() bool {
	return s.requireTLS
}
