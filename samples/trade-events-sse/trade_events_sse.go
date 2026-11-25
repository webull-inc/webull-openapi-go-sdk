// Trade events over SSE demo — the HTTP/2 event-stream alternative to gRPC
// (samples/trade-events). Only one channel can hold the app key's sole
// trade-event subscription at a time.
//
// Run: go run ./samples/trade-events-sse
package main

import (
	"context"
	"log"

	"github.com/webull-inc/webull-openapi-go-sdk/events"
	samplecfg "github.com/webull-inc/webull-openapi-go-sdk/samples/config"
)

// ─── Configuration ──────────────────────────────────────────────────────────
// Values left as "<...>" placeholders fall back to the project-root .env
// (see .env.example); fill them in to run this sample standalone.
const (
	optionalAPIEndpoint      = "<api_endpoint>"
	optionalEventAPIEndpoint = "<event_api_endpoint>" // reads optional_event_api_endpoint from .env
	yourAppKey               = "<your_app_key>"
	yourAppSecret            = "<your_app_secret>"
	regionID                 = "<region_id>" // hk or us
	accountID                = "<your_account_id>"
)

func main() {
	c := samplecfg.NewClientWith(optionalAPIEndpoint, yourAppKey, yourAppSecret, regionID,
		samplecfg.WithEventsEndpoint(optionalEventAPIEndpoint))
	ctx := context.Background()

	// SSE trade events only require app-key signing; no Init() / 2FA token
	// is needed (mirrors the typescript-sdk examples).
	acctID := samplecfg.AccountIDWith(accountID)

	// The SSE host comes from the client: optionalEventAPIEndpoint above (or
	// the region default). Use events.WithSSEPort / WithSSETLS for a
	// non-standard port or a plaintext test gateway.
	sse, err := events.NewSSEClient(c)
	if err != nil {
		log.Fatalf("NewSSEClient: %v", err)
	}

	sse.OnLog(func(level, msg string) {
		log.Printf("[%s] %s", level, msg)
	})
	sse.OnConnect(func(resp *events.SseSubscribeResponse) {
		log.Printf("subscribe success: %s", resp.Payload)
	})
	sse.OnEventsMessage(func(resp *events.SseSubscribeResponse) {
		samplecfg.Dump("TradeEvent", resp)
	})
	sse.OnFatalError(func(resp *events.SseSubscribeResponse) bool {
		log.Printf("fatal: %s - %s", resp.Event, resp.Payload)
		return false // stop; return true to keep reconnecting with backoff
	})

	// Blocks until the retry policy gives up or a fatal frame stops it.
	if err := sse.Subscribe(ctx, []string{acctID}); err != nil {
		log.Fatalf("Subscribe: %v", err)
	}
}
