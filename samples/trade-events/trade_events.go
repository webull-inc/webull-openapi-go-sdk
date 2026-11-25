// Trade events over gRPC demo — subscribes to order/position/option pushes
// for your account. Only app-key signing is needed (no 2FA / Init).
//
// Run: go run ./samples/trade-events
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// gRPC trade events only require app-key signing; no Init() / 2FA token
	// is needed (mirrors the typescript-sdk examples).
	acctID := samplecfg.AccountIDWith(accountID)

	grpcClient, err := events.NewGRPCClient(c,
		events.WithGRPCRetries(5),
		events.WithGRPCRetryDelay(3*time.Second),
	)
	if err != nil {
		log.Fatalf("NewGRPCClient: %v", err)
	}
	defer grpcClient.Close()

	// Subscribe to trade events for the account. The SDK subscribes to order,
	// position and option events (bitmask 7) automatically.
	ch, err := grpcClient.Subscribe(ctx, &events.SubscribeRequest{
		Accounts: []string{acctID},
	})
	if err != nil {
		log.Fatalf("Subscribe: %v", err)
	}
	fmt.Println("subscribed to trade events (gRPC), waiting... (Ctrl+C to exit)")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case event, ok := <-ch:
			if !ok {
				fmt.Println("event stream closed")
				return
			}
			samplecfg.Dump("TradeEvent", event)
		case <-sig:
			fmt.Println("shutting down...")
			cancel()
			return
		}
	}
}
