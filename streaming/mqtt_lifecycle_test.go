package streaming

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// doneToken is an already-completed paho token.
type doneToken struct{ err error }

func (t doneToken) Wait() bool                     { return true }
func (t doneToken) WaitTimeout(time.Duration) bool { return true }
func (t doneToken) Error() error                   { return t.err }
func (t doneToken) Done() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

// fakeMQTT is an in-memory mqtt.Client. connectResults scripts the outcome of
// each Connect call (nil = success); once exhausted, Connect succeeds.
type fakeMQTT struct {
	mu             sync.Mutex
	open           bool
	connectResults []error
	connects       int
	disconnects    int
	subscribeErr   error
	onConnect      func() // runs after a successful Connect, like paho's OnConnect
}

func (f *fakeMQTT) IsConnected() bool { return f.IsConnectionOpen() }
func (f *fakeMQTT) IsConnectionOpen() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.open
}
func (f *fakeMQTT) Connect() mqtt.Token {
	f.mu.Lock()
	f.connects++
	var err error
	if len(f.connectResults) > 0 {
		err, f.connectResults = f.connectResults[0], f.connectResults[1:]
	}
	f.open = err == nil
	cb := f.onConnect
	f.mu.Unlock()
	if err == nil && cb != nil {
		cb()
	}
	return doneToken{err: err}
}
func (f *fakeMQTT) Disconnect(uint) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.disconnects++
	f.open = false
}
func (f *fakeMQTT) Publish(string, byte, bool, interface{}) mqtt.Token { return doneToken{} }
func (f *fakeMQTT) Subscribe(string, byte, mqtt.MessageHandler) mqtt.Token {
	return doneToken{err: f.subscribeErr}
}
func (f *fakeMQTT) SubscribeMultiple(map[string]byte, mqtt.MessageHandler) mqtt.Token {
	return doneToken{}
}
func (f *fakeMQTT) Unsubscribe(...string) mqtt.Token        { return doneToken{} }
func (f *fakeMQTT) AddRoute(string, mqtt.MessageHandler)    {}
func (f *fakeMQTT) OptionsReader() mqtt.ClientOptionsReader { return mqtt.ClientOptionsReader{} }
func (f *fakeMQTT) counts() (connects, disconnects int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.connects, f.disconnects
}
func (f *fakeMQTT) drop()                   { f.mu.Lock(); f.open = false; f.mu.Unlock() }
func (f *fakeMQTT) script(results ...error) { f.mu.Lock(); f.connectResults = results; f.mu.Unlock() }
func (f *fakeMQTT) setOnConnect(fn func())  { f.mu.Lock(); f.onConnect = fn; f.mu.Unlock() }

// newSupervisedClient builds an MQTTClient around fake and starts the
// reconnect supervisor, as NewMQTTClient does after the first connect.
func newSupervisedClient(t *testing.T, fake *fakeMQTT, opts ...MQTTOption) *MQTTClient {
	t.Helper()
	m := &MQTTClient{
		mqttClient: fake,
		backoff:    FixedBackoff{},
		store:      newSubscriptionStore(),
		logger:     webull.NewClient("k", "s", webull.RegionUS).NamedLogger("mqtt-test"),
		lost:       make(chan struct{}, 1),
	}
	for _, opt := range opts {
		opt(m)
	}
	m.ctx, m.cancel = context.WithCancel(context.Background())
	fake.open = true
	go m.superviseReconnects()
	t.Cleanup(m.Close)
	return m
}

// connectionLost mimics paho's ConnectionLost handler.
func connectionLost(m *MQTTClient, fake *fakeMQTT) {
	fake.drop()
	select {
	case m.lost <- struct{}{}:
	default:
	}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestMQTT_ReconnectsAfterConnectionLost(t *testing.T) {
	fake := &fakeMQTT{}
	m := newSupervisedClient(t, fake)
	fake.script(errors.New("refused"), nil)

	connectionLost(m, fake)
	waitFor(t, "reconnect", fake.IsConnectionOpen)
	if c, _ := fake.counts(); c != 2 {
		t.Errorf("connect attempts = %d, want 2 (one failure, one success)", c)
	}
}

// A drop that happens while the previous reconnect is still finishing must
// trigger another reconnect (it used to be discarded by a TryLock).
func TestMQTT_LossDuringReconnectIsNotDropped(t *testing.T) {
	fake := &fakeMQTT{}
	m := newSupervisedClient(t, fake)

	var once sync.Once
	fake.setOnConnect(func() {
		once.Do(func() { connectionLost(m, fake) }) // drops right after the first reconnect
	})
	connectionLost(m, fake)

	waitFor(t, "second reconnect", func() bool {
		c, _ := fake.counts()
		return c >= 2 && fake.IsConnectionOpen()
	})
}

func TestMQTT_GiveUpIsReported(t *testing.T) {
	fake := &fakeMQTT{}
	var got atomic.Value
	m := newSupervisedClient(t, fake,
		WithMQTTRetries(2),
		WithMQTTOnError(func(err error) { got.Store(err) }),
	)
	fake.script(errors.New("refused"), errors.New("refused"), errors.New("refused"))

	connectionLost(m, fake)
	waitFor(t, "give-up error", func() bool { return got.Load() != nil })
	if err := got.Load().(error); !errors.Is(err, ErrReconnectGaveUp) {
		t.Errorf("error = %v, want ErrReconnectGaveUp", err)
	}
	if c, _ := fake.counts(); c != 2 {
		t.Errorf("connect attempts = %d, want 2", c)
	}
}

func TestMQTT_CloseDisconnectsEvenWhenNotConnected(t *testing.T) {
	fake := &fakeMQTT{}
	m := newSupervisedClient(t, fake)
	fake.drop() // e.g. a reconnect is in progress, IsConnected is false

	m.Close()
	if _, d := fake.counts(); d != 1 {
		t.Errorf("disconnects = %d, want 1", d)
	}
	m.Close() // idempotent
	if _, d := fake.counts(); d != 1 {
		t.Errorf("disconnects after second Close = %d, want 1", d)
	}
}

// If Close runs while a reconnect attempt is connecting, the connection that
// attempt opens must be closed again.
func TestMQTT_ConnectionOpenedAfterCloseIsDisconnected(t *testing.T) {
	fake := &fakeMQTT{}
	m := newSupervisedClient(t, fake)
	fake.setOnConnect(func() {
		m.mu.Lock()
		m.closed = true // Close's flag flips while Connect is in flight
		m.mu.Unlock()
	})

	connectionLost(m, fake)
	waitFor(t, "disconnect of the late connection", func() bool {
		_, d := fake.counts()
		return d >= 1 && !fake.IsConnectionOpen()
	})
}

func TestMQTT_ReplayFailureIsReported(t *testing.T) {
	fake := &fakeMQTT{subscribeErr: errors.New("not authorized")}
	var got atomic.Value
	m := newSupervisedClient(t, fake, WithMQTTOnError(func(err error) { got.Store(err) }))
	m.store.addTopic("snapshot", 1)

	m.replaySubscriptions(fake)
	if got.Load() == nil {
		t.Fatal("a failed topic re-subscribe must be reported through WithMQTTOnError")
	}
}

func TestNewMQTTClient_ValidatesArguments(t *testing.T) {
	api := webull.NewClient("k", "s", webull.RegionUS)
	var ve *webull.ValidationError
	if _, err := NewMQTTClient(nil, &MQTTCredentials{SessionID: "s"}); !errors.As(err, &ve) {
		t.Errorf("nil api client: error = %v, want ValidationError", err)
	}
	if _, err := NewMQTTClient(api, nil); !errors.As(err, &ve) {
		t.Errorf("nil creds: error = %v, want ValidationError", err)
	}
	if _, err := NewMQTTClient(api, &MQTTCredentials{}); !errors.As(err, &ve) || ve.Field != "session_id" {
		t.Errorf("empty session id: error = %v, want ValidationError on session_id", err)
	}
}
