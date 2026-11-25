package streaming

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

const (
	// defaultMaxRetries bounds MQTT reconnect attempts. 0 means retry forever.
	defaultMaxRetries = 0
	// defaultRetryDelay is the default reconnect interval (10s).
	defaultRetryDelay = 10 * time.Second
	defaultQoS        = 1
	// defaultMQTTPort is the broker port used when MQTTCredentials.Port is zero.
	// Whether the connection uses TLS is controlled separately by
	// MQTTCredentials.TLS.
	defaultMQTTPort = 1883
	// minReconnectDelay keeps a zero or negative backoff from spinning in a
	// tight reconnect loop.
	minReconnectDelay = 100 * time.Millisecond
	disconnectQuiesce = 250 // milliseconds
)

// ErrReconnectGaveUp is reported through WithMQTTOnError when the client stops
// reconnecting after WithMQTTRetries consecutive failed attempts.
var ErrReconnectGaveUp = errors.New("streaming: MQTT reconnect gave up")

// MessageHandler is called when a message is received on a subscribed topic.
type MessageHandler func(topic string, payload []byte)

// MQTTClient manages an MQTT connection for real-time market data streaming.
//
// On an unexpected disconnect the client reconnects automatically using the
// configured backoff strategy (default: fixed 10s, unlimited attempts) and, on
// every successful reconnect, replays its subscriptions: it re-subscribes the
// tracked MQTT topics and re-issues the HTTP subscribe calls recorded via
// SubscribeAndTrack. This replays HTTP subscription registration after a
// ApiSubscriptionManager behavior.
type MQTTClient struct {
	apiClient  *webull.Client
	mqttClient mqtt.Client
	service    *Service
	onMessage  MessageHandler
	maxRetries int
	backoff    BackoffStrategy
	store      *subscriptionStore
	logger     webull.LoggerWithError
	onError    func(error)

	ctx    context.Context
	cancel context.CancelFunc

	// lost carries connection-lost signals to the single reconnect
	// supervisor goroutine. The buffer of 1 coalesces bursts without ever
	// dropping a signal that arrives while a reconnect is in progress.
	lost chan struct{}

	mu     sync.Mutex
	closed bool
}

// MQTTOption configures optional MQTTClient parameters.
type MQTTOption func(*MQTTClient)

// WithMQTTRetries sets the maximum number of reconnection attempts.
// A value <= 0 means reconnect indefinitely (the default).
func WithMQTTRetries(n int) MQTTOption {
	return func(m *MQTTClient) { m.maxRetries = n }
}

// WithMQTTRetryDelay sets a fixed delay between reconnection attempts.
// It is shorthand for WithMQTTBackoff(FixedBackoff{Delay: d}).
func WithMQTTRetryDelay(d time.Duration) MQTTOption {
	return func(m *MQTTClient) { m.backoff = FixedBackoff{Delay: d} }
}

// WithMQTTBackoff sets the backoff strategy used between reconnect attempts.
func WithMQTTBackoff(b BackoffStrategy) MQTTOption {
	return func(m *MQTTClient) {
		if b != nil {
			m.backoff = b
		}
	}
}

// WithMQTTOnMessage sets the callback for incoming MQTT messages. The topic is
// the payload type (see SubType); decode the payload with Decoder.Decode.
// The callback runs on the MQTT dispatcher goroutine and must not block, or
// it delays every following message. No new callback starts after Close
// returns.
func WithMQTTOnMessage(fn MessageHandler) MQTTOption {
	return func(m *MQTTClient) { m.onMessage = fn }
}

// WithMQTTOnError sets a callback for failures the client cannot recover from
// on its own: giving up reconnecting (the error wraps ErrReconnectGaveUp) and
// failing to restore a topic or HTTP subscription after a reconnect. It runs
// on a background goroutine and must not block.
func WithMQTTOnError(fn func(err error)) MQTTOption {
	return func(m *MQTTClient) { m.onError = fn }
}

// WithMQTTService wires a streaming Service so the client can replay HTTP
// subscribe calls after a reconnect. Without it, reconnect still restores MQTT
// topic subscriptions but cannot re-register server-side subscriptions.
func WithMQTTService(svc *Service) MQTTOption {
	return func(m *MQTTClient) { m.service = svc }
}

// NewMQTTClient connects to the MQTT broker described by creds and returns a
// client for real-time market data.
func NewMQTTClient(apiClient *webull.Client, creds *MQTTCredentials, opts ...MQTTOption) (*MQTTClient, error) {
	if apiClient == nil {
		return nil, &webull.ValidationError{Field: "apiClient", Message: "required"}
	}
	if creds == nil || creds.SessionID == "" {
		return nil, &webull.ValidationError{Field: "session_id", Message: "required"}
	}

	host := creds.Host
	if host == "" {
		host = apiClient.Host(webull.ModuleQuotes)
	}
	if host == "" {
		return nil, fmt.Errorf("streaming: no quotes endpoint for region %s; set MQTTCredentials.Host", apiClient.Region())
	}
	port := creds.Port
	if port <= 0 {
		port = defaultMQTTPort
	}
	tlsEnabled := creds.TLS == nil || *creds.TLS

	// The username is the app key, the password is a value the server
	// ignores, and the client ID is the session ID. Callers never supply
	// these.
	username := apiClient.AppKey()
	password := randomMQTTPassword()

	m := &MQTTClient{
		lost:       make(chan struct{}, 1),
		apiClient:  apiClient,
		maxRetries: defaultMaxRetries,
		backoff:    FixedBackoff{Delay: defaultRetryDelay},
		store:      newSubscriptionStore(),
		logger:     apiClient.NamedLogger("mqtt-client"),
	}
	for _, opt := range opts {
		opt(m)
	}
	m.ctx, m.cancel = context.WithCancel(context.Background())

	scheme := "ssl"
	if !tlsEnabled {
		scheme = "tcp"
	}
	mqttOpts := mqtt.NewClientOptions().
		AddBroker(fmt.Sprintf("%s://%s:%d", scheme, host, port)).
		SetClientID(creds.SessionID).
		SetUsername(username).
		SetPassword(password).
		// Drive reconnect ourselves so WithMQTTRetries/WithMQTTBackoff take
		// effect and we can replay subscriptions on every reconnect.
		SetAutoReconnect(false).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			m.logger.Warn("MQTT connection lost", "err", err)
			select {
			case m.lost <- struct{}{}:
			default: // a reconnect is already pending
			}
		}).
		SetOnConnectHandler(func(c mqtt.Client) {
			m.logger.Info("MQTT connected", "host", host, "port", port)
			m.replaySubscriptions(c)
		})

	if m.onMessage != nil {
		mqttOpts.SetDefaultPublishHandler(func(_ mqtt.Client, msg mqtt.Message) {
			if m.isClosed() {
				return
			}
			if m.logger.IsDebugEnabled() {
				m.logger.Debug("MQTT message received", "topic", msg.Topic(), "payload_size", len(msg.Payload()))
			}
			// Guard against panics in the user callback so a single bad message
			// cannot crash the Paho dispatcher goroutine.
			defer func() {
				if r := recover(); r != nil {
					m.logger.Error("panic in MQTT onMessage callback", "topic", msg.Topic(), "panic", r)
				}
			}()
			m.onMessage(msg.Topic(), msg.Payload())
		})
	}

	// Assign the client before Connect: paho starts the handler goroutines
	// (which use m.mqttClient) from inside Connect.
	m.mqttClient = mqtt.NewClient(mqttOpts)
	token := m.mqttClient.Connect()
	token.Wait()
	if err := token.Error(); err != nil {
		m.logger.ErrorErr("MQTT connect failed", err, "host", host, "port", port)
		m.cancel()
		return nil, fmt.Errorf("streaming: MQTT connect: %w", err)
	}

	go m.superviseReconnects()

	// Subscribe to the credential topic if provided. Tracked so it is restored
	// automatically on reconnect.
	if creds.Topic != "" {
		if err := m.subscribeTopic(creds.Topic, defaultQoS); err != nil {
			m.Close()
			return nil, err
		}
	}

	return m, nil
}

// subscribeTopic subscribes to an MQTT topic and records it for replay.
func (m *MQTTClient) subscribeTopic(topic string, qos byte) error {
	subToken := m.mqttClient.Subscribe(topic, qos, nil)
	subToken.Wait()
	if err := subToken.Error(); err != nil {
		m.logger.ErrorErr("MQTT subscribe failed", err, "topic", topic)
		return fmt.Errorf("streaming: MQTT subscribe to topic %s: %w", topic, err)
	}
	m.store.addTopic(topic, qos)
	m.logger.Info("MQTT subscribed", "topic", topic)
	return nil
}

// SubscribeAndTrack issues an HTTP subscribe call and records the subscription
// so it is automatically re-registered after an MQTT reconnect.
//
// It requires a Service, provided via WithMQTTService. Use this instead of
// calling Service.Subscribe directly when you want reconnect to restore
// server-side subscriptions.
func (m *MQTTClient) SubscribeAndTrack(ctx context.Context, req *SubscribeRequest) (*SubscribeResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if m.service == nil {
		return nil, fmt.Errorf("streaming: SubscribeAndTrack requires WithMQTTService")
	}
	resp, err := m.service.Subscribe(ctx, req)
	if err != nil {
		return nil, err
	}
	m.store.addGroup(subscription{
		SessionID:         req.SessionID,
		Symbols:           req.Symbols,
		Category:          req.Category,
		SubTypes:          req.SubTypes,
		Depth:             req.Depth,
		OvernightRequired: req.OvernightRequired,
	})
	return resp, nil
}

// UnsubscribeAndTrack issues an HTTP unsubscribe call and stops tracking the
// matching subscription so it is not replayed on reconnect.
func (m *MQTTClient) UnsubscribeAndTrack(ctx context.Context, req *UnsubscribeRequest) (*SubscribeResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if m.service == nil {
		return nil, fmt.Errorf("streaming: UnsubscribeAndTrack requires WithMQTTService")
	}
	resp, err := m.service.Unsubscribe(ctx, req)
	if err != nil {
		return nil, err
	}
	m.store.removeGroup(req.SessionID, req.Symbols, req.Category, req.SubTypes, req.UnsubscribeAll)
	return resp, nil
}

// superviseReconnects is the only goroutine that reconnects. It waits for a
// connection-lost signal and runs a reconnect cycle, until the client closes.
func (m *MQTTClient) superviseReconnects() {
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-m.lost:
		}
		if m.mqttClient.IsConnectionOpen() {
			continue // stale signal: already connected again
		}
		if err := m.reconnect(); err != nil {
			m.logger.ErrorErr("MQTT reconnect stopped", err)
			m.reportError(err)
			return
		}
	}
}

// reconnect retries the connection with the configured backoff. It returns
// nil once connected or when the client is closed, and an error wrapping
// ErrReconnectGaveUp when the retry budget is exhausted.
func (m *MQTTClient) reconnect() error {
	var lastErr error
	for attempt := 1; ; attempt++ {
		if m.isClosed() {
			return nil
		}
		if m.maxRetries > 0 && attempt > m.maxRetries {
			return fmt.Errorf("%w after %d attempts: %v", ErrReconnectGaveUp, m.maxRetries, lastErr)
		}
		delay := m.backoff.NextDelay(attempt)
		if delay < minReconnectDelay {
			delay = minReconnectDelay
		}
		m.logger.Warn("MQTT reconnecting", "attempt", attempt, "delay", delay)
		if !sleepCtx(m.ctx, delay) {
			return nil
		}
		token := m.mqttClient.Connect()
		token.Wait()
		if err := token.Error(); err != nil {
			lastErr = err
			m.logger.Warn("MQTT reconnect attempt failed", "attempt", attempt, "err", err)
			continue
		}
		if m.isClosed() {
			// Close ran while connecting: do not leave this connection open.
			m.mqttClient.Disconnect(disconnectQuiesce)
			return nil
		}
		// The OnConnect handler replays subscriptions.
		m.logger.Info("MQTT reconnected", "attempt", attempt)
		return nil
	}
}

// replaySubscriptions re-subscribes tracked MQTT topics and re-issues the
// recorded HTTP subscribe calls. It runs on every (re)connect; failures are
// logged and reported through WithMQTTOnError.
func (m *MQTTClient) replaySubscriptions(c mqtt.Client) {
	for topic, qos := range m.store.snapshotTopics() {
		token := c.Subscribe(topic, qos, nil)
		token.Wait()
		if err := token.Error(); err != nil {
			m.logger.ErrorErr("MQTT topic re-subscribe failed", err, "topic", topic)
			m.reportError(fmt.Errorf("streaming: re-subscribe topic %s: %w", topic, err))
			continue
		}
		m.logger.Debug("MQTT topic re-subscribed", "topic", topic)
	}

	if m.service == nil {
		return
	}
	for _, sub := range m.store.snapshotGroups() {
		if m.isClosed() {
			return
		}
		req := &SubscribeRequest{
			SessionID:         sub.SessionID,
			Symbols:           sub.Symbols,
			Category:          sub.Category,
			SubTypes:          sub.SubTypes,
			Depth:             sub.Depth,
			OvernightRequired: sub.OvernightRequired,
		}
		if _, err := m.service.Subscribe(m.ctx, req); err != nil {
			m.logger.ErrorErr("HTTP re-subscribe failed", err,
				"category", sub.Category, "symbols", sub.Symbols)
			m.reportError(fmt.Errorf("streaming: re-subscribe %s %v: %w", sub.Category, sub.Symbols, err))
			continue
		}
		m.logger.Info("HTTP subscription restored", "category", sub.Category, "symbols", sub.Symbols)
	}
}

// reportError passes err to the WithMQTTOnError callback, if any, guarding
// against a panicking callback.
func (m *MQTTClient) reportError(err error) {
	if m.onError == nil || m.isClosed() {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			m.logger.Error("panic in MQTT onError callback", "panic", r)
		}
	}()
	m.onError(err)
}

func (m *MQTTClient) isClosed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
}

// Close disconnects the MQTT client and stops reconnecting. It does not block
// on an in-flight reconnect attempt (so it is safe to call from callbacks);
// that attempt is aborted, and no new message or error callback starts after
// Close returns. It is safe to call more than once.
func (m *MQTTClient) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	m.mu.Unlock()

	if m.cancel != nil {
		m.cancel()
	}
	if m.mqttClient != nil {
		// Disconnect unconditionally: IsConnected is false while a reconnect
		// is in progress, and paho's Disconnect also aborts that attempt.
		m.mqttClient.Disconnect(disconnectQuiesce)
	}
	m.logger.Info("MQTT client closed")
}

// IsConnected returns whether the MQTT client is currently connected.
func (m *MQTTClient) IsConnected() bool {
	if m.mqttClient == nil {
		return false
	}
	return m.mqttClient.IsConnected()
}

// randomMQTTPassword returns a random password. The server validates the app
// key via the username and ignores this value; it falls back to a fixed
// non-empty string if the system RNG fails.
func randomMQTTPassword() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "webull-openapi"
	}
	return hex.EncodeToString(b)
}
