package streaming

import "github.com/webull-inc/webull-openapi-go-sdk/webull"

// SubscribeRequest is the request body for subscribing to real-time market data.
type SubscribeRequest struct {
	SessionID         string          `json:"session_id"`
	Symbols           []string        `json:"symbols"`
	Category          webull.Category `json:"category"`
	SubTypes          []string        `json:"sub_types"`
	Depth             int             `json:"depth,omitempty"`
	OvernightRequired bool            `json:"overnight_required,omitempty"`
}

// UnsubscribeRequest is the request body for unsubscribing from market data.
type UnsubscribeRequest struct {
	SessionID      string          `json:"session_id"`
	Symbols        []string        `json:"symbols,omitempty"`
	Category       webull.Category `json:"category,omitempty"`
	SubTypes       []string        `json:"sub_types,omitempty"`
	UnsubscribeAll bool            `json:"unsubscribe_all,omitempty"`
}

// SubscribeResponse is the response from the subscribe/unsubscribe API.
type SubscribeResponse struct {
	SessionID string `json:"session_id,omitempty"`
}

// MQTTCredentials configures the real-time market-data MQTT connection.
//
// Only SessionID is required: the username and password are derived from the
// client (username = app key, password = a random value the server ignores)
// and the client ID is the session ID, so callers never provide those directly.
type MQTTCredentials struct {
	// SessionID identifies this streaming session (also used as the MQTT
	// client ID). Generate a unique value per connection, e.g. a UUID.
	SessionID string
	// Host overrides the market-data MQTT broker host. Empty resolves to the
	// quotes endpoint of the client's region.
	Host string
	// Port is the MQTT broker port. Zero uses the default port, 1883. Whether
	// the connection uses TLS is set separately by TLS.
	Port int
	// TLS selects a TLS (ssl://) connection. It defaults to true; set a
	// pointer to false only for a plaintext test broker.
	TLS *bool
	// Topic, when set, is subscribed on connect and restored on reconnect.
	Topic string
}
