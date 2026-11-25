// Real-time streaming demo (MQTT) — connects to the quotes broker; the SDK
// derives MQTT auth from the app key (username = app key), no 2FA needed.
// Two hosts: api endpoint for HTTP subscribe/unsubscribe, quotes endpoint
// for the MQTT data connection.
//
// Run: go run ./samples/data_streaming
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	samplecfg "github.com/webull-inc/webull-openapi-go-sdk/samples/config"
	"github.com/webull-inc/webull-openapi-go-sdk/streaming"
	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ─── Configuration ──────────────────────────────────────────────────────────
// Values left as "<...>" placeholders fall back to the project-root .env
// (see .env.example); fill them in to run this sample standalone.
const (
	optionalAPIEndpoint    = "<api_endpoint>"
	optionalQuotesEndpoint = "<quotes_endpoint>" // reads optional_quotes_endpoint from .env
	yourAppKey             = "<your_app_key>"
	yourAppSecret          = "<your_app_secret>"
	regionID               = "<region_id>" // hk or us
)

func main() {
	c := samplecfg.NewClientWith(optionalAPIEndpoint, yourAppKey, yourAppSecret, regionID,
		samplecfg.WithQuotesEndpoint(optionalQuotesEndpoint))
	ctx := context.Background()

	// No Init() / 2FA needed: MQTT auth and HTTP subscribe use app-key signing.
	sessionID := samplecfg.Get("mqtt_session_id")
	if sessionID == "" {
		sessionID = newSessionID()
	}
	port, _ := strconv.Atoi(samplecfg.Get("mqtt_port"))

	// Host is left empty so it resolves from the client's quotes endpoint
	// (optionalQuotesEndpoint above, or the region default).
	creds := &streaming.MQTTCredentials{
		SessionID: sessionID,
		Port:      port, // 0: default 1883 (TLS)
	}

	decoder := streaming.NewDecoder()
	svc := streaming.NewService(c)

	mqttClient, err := streaming.NewMQTTClient(c, creds,
		// Wire the service so subscriptions are automatically re-registered
		// after an MQTT reconnect.
		streaming.WithMQTTService(svc),
		streaming.WithMQTTOnError(func(err error) {
			log.Printf("MQTT error: %v", err)
		}),
		streaming.WithMQTTOnMessage(func(topic string, payload []byte) {
			// Empty system frames (e.g. the broker's "echo" topic on some
			// gateways) carry no market data.
			if len(payload) == 0 {
				return
			}
			// The topic is the payload type (quote, snapshot, tick, event-*,
			// notice); market data arrives as protobuf.
			v, err := decoder.Decode(streaming.SubType(topic), payload)
			if err != nil {
				// Non-market-data topics (echo etc.) are not decodable; show
				// raw bytes once instead of erroring.
				fmt.Printf("raw message on topic %q (%d bytes)\n", topic, len(payload))
				return
			}
			samplecfg.Dump(topic, v)
		}),
	)
	if err != nil {
		log.Fatalf("NewMQTTClient: %v", err)
	}
	defer mqttClient.Close()

	// Subscribe to real-time quotes. SubscribeAndTrack records the subscription
	// so it is replayed automatically if the connection drops and reconnects.
	// The HTTP session registry can lag the MQTT connection by a second or so;
	// retry the transient 417 INVALID_SESSION (up to ~20s) before giving up:
	// the gateway's HTTP session registry can lag the MQTT connection and
	// sessions are re-validated periodically.
	for attempt := 1; ; attempt++ {
		_, err = mqttClient.SubscribeAndTrack(ctx, &streaming.SubscribeRequest{
			SessionID: sessionID,
			Symbols:   []string{"AAPL", "TSLA"},
			Category:  webull.CategoryUSStock,
			SubTypes:  []string{"QUOTE", "SNAPSHOT", "TICK"}, // uppercase, as the server expects
		})
		if err == nil || attempt >= 7 ||
			!strings.Contains(err.Error(), "INVALID_SESSION") {
			break
		}
		fmt.Printf("retry %d in 3s: %v\n", attempt, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("Subscribe: %v", err)
	}
	fmt.Println("subscribed, waiting for data... (Ctrl+C to exit)")

	// Wait for interrupt signal.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	// Unsubscribe.
	_, err = mqttClient.UnsubscribeAndTrack(ctx, &streaming.UnsubscribeRequest{
		SessionID:      sessionID,
		UnsubscribeAll: true,
	})
	if err != nil {
		log.Printf("Unsubscribe: %v", err)
	}
	fmt.Println("unsubscribed, exiting")
}

// newSessionID returns a random hex session ID for the sample.
func newSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
