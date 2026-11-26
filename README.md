# Webull OpenAPI Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/webull-inc/webull-openapi-go-sdk.svg)](https://pkg.go.dev/github.com/webull-inc/webull-openapi-go-sdk)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

> **Note**: This is the new version of Webull SDK, currently applicable only to Webull Hong Kong, Webull US, Webull JP, Webull SG, Webull TH, Webull AU, Webull MY, Webull UK, Webull BR, Webull MX, Webull ZA, or Webull EU customers.

Webull OpenAPI is designed to provide convenient, fast, and secure services for quantitative trading investors. Webull is committed to helping every quantitative trader achieve flexible trading or market data strategies.

## Key Features

- **Trading Management**: Place orders, modify orders, cancel orders, query orders, etc.
- **Market Data**: Query stock/ETF/futures/crypto/event contract market data via HTTP API
- **Account Information**: Query account balance and positions
- **Real-time Subscriptions**: Subscribe to order status changes, real-time quotes, etc.

## Requirements

- Please generate app key and app secret on Webull website first

| Broker | Link |
|--------|------|
| Webull HK | https://www.webull.hk/open-api |
| Webull US | https://www.webull.com/center#openApiManagement |
| Webull JP | https://www.webull.co.jp/center/openapi/manage |
| Webull SG | https://www.webull.com.sg/open-api-management |
| Webull TH | https://www.webull.co.th/open-api-management |
| Webull AU | https://www.webull.com.au/open-api-management |
| Webull MY | https://www.webull.com.my/open-api-management |
| Webull UK | https://www.webull-uk.com/open-api-management |
| Webull BR | https://www.webull.com.br/open-api-management |
| Webull MX | https://www.webull.com.mx/open-api-management |
| Webull ZA | https://www.webull.co.za/open-api-management |
| Webull EU | https://www.webull.eu/open-api-management |

- **Go 1.26** or higher is required

## Installation

```bash
go get github.com/webull-inc/webull-openapi-go-sdk
```

## API Protocols

Webull OpenAPI provides three underlying protocols supporting trading, order status subscription, and real-time market data.

| Protocol | Description |
|----------|-------------|
| HTTP | Trading, account, K-line, snapshot and other data API services |
| gRPC | Real-time push messages for order status changes |
| MQTT | Real-time market data service |

## Developer Documentation

| Broker | Link |
|--------|------|
| Webull HK | https://developer.webull.hk/apis/docs |
| Webull US | https://developer.webull.com/apis/docs |
| Webull JP | https://developer.webull.co.jp/apis/docs |
| Webull SG | https://developer.webull.com.sg/apis/docs |
| Webull TH | https://developer.webull.co.th/apis/docs |
| Webull AU | https://developer.webull.com.au/apis/docs |
| Webull MY | https://developer.webull.com.my/apis/docs |
| Webull UK | https://developer.webull-uk.com/apis/docs |
| Webull BR | https://developer.webull.com.br/apis/docs |
| Webull MX | https://developer.webull.com.mx/apis/docs |
| Webull ZA | https://developer.webull.co.za/apis/docs |
| Webull EU | https://developer.webull.eu/apis/docs |

## Quick Start

### Create Client

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func main() {
    // Create client
    client := webull.NewClient(
        "your-app-key",
        "your-app-secret",
        webull.RegionHK, // Supports: RegionUS, RegionHK, RegionJP, RegionSG, RegionTH, RegionAU, RegionMY, RegionUK, RegionBR, RegionMX, RegionZA, RegionEU
    )

    // Initialize 2FA Token (if account has 2FA enabled)
    if err := client.Init(context.Background()); err != nil {
        log.Fatalf("Initialization failed: %v", err)
    }

    // Use client...
}
```

### Query Account List

```go
import "github.com/webull-inc/webull-openapi-go-sdk/account"

func getAccounts(client *webull.Client) {
    svc := account.NewService(client)
    accounts, err := svc.GetAccountList(context.Background())
    if err != nil {
        log.Fatalf("Failed to query accounts: %v", err)
    }
    for _, acc := range accounts {
        fmt.Printf("Account ID: %s, Type: %s\n", acc.AccountID, acc.AccountType)
    }
}
```

### Query Account Balance

```go
func getBalance(client *webull.Client, accountID string) {
    svc := account.NewService(client)
    balance, err := svc.GetBalance(context.Background(), accountID)
    if err != nil {
        log.Fatalf("Failed to query balance: %v", err)
    }
    fmt.Printf("Total Net Liquidation Value: %s\n", balance.TotalNetLiquidationValue)
}
```

### Query Positions

```go
func getPositions(client *webull.Client, accountID string) {
    svc := account.NewService(client)
    positions, err := svc.GetPositions(context.Background(), accountID)
    if err != nil {
        log.Fatalf("Failed to query positions: %v", err)
    }
    for _, pos := range positions {
        fmt.Printf("Symbol: %s, Quantity: %s\n", pos.Symbol, pos.Quantity)
    }
}
```

### Place Order

```go
import "github.com/webull-inc/webull-openapi-go-sdk/order"

func placeOrder(client *webull.Client, accountID string) {
    svc := order.NewService(client)
    req := &order.PlaceOrderRequest{
        AccountID: accountID,
        NewOrders: []order.TradeOrderItem{
            {
                Symbol:         "AAPL",
                Market:         "US",
                InstrumentType: "EQUITY",
                Side:           "BUY",
                OrderType:      "LIMIT",
                TimeInForce:    "DAY",
                EntrustType:    "QTY",
                Quantity:       "1",
                LimitPrice:     "150.00",
                ClientOrderID:  "my-order-001",
            },
        },
    }
    resp, err := svc.PlaceOrder(context.Background(), req)
    if err != nil {
        log.Fatalf("Failed to place order: %v", err)
    }
    fmt.Printf("Order ID: %s\n", resp.ClientOrderID)
}
```

### Query Market Data

```go
import "github.com/webull-inc/webull-openapi-go-sdk/quotes"

func getStockSnapshot(client *webull.Client) {
    svc := quotes.NewService(client)
    snapshots, err := svc.GetStockSnapshots(context.Background(), quotes.StockSnapshotRequest{
        Symbols:  "AAPL,TSLA",
        Category: "US_STOCK",
    })
    if err != nil {
        log.Fatalf("Failed to query snapshot: %v", err)
    }
    for _, s := range snapshots {
        fmt.Printf("Symbol: %s, Price: %s\n", s.Symbol, s.Price)
    }
}
```

### MQTT Real-time Market Data Subscription

```go
import "github.com/webull-inc/webull-openapi-go-sdk/streaming"

func subscribeQuotes(client *webull.Client, ctx context.Context) {
    // The SDK derives the MQTT username/password from your app key; you only
    // provide a session ID. Host defaults to the region's quotes endpoint.
    sessionID := "<unique_session_id>" // e.g. a UUID, unique per connection
    creds := &streaming.MQTTCredentials{SessionID: sessionID}

    mqttClient, err := streaming.NewMQTTClient(client, creds,
        streaming.WithMQTTOnMessage(func(topic string, payload []byte) {
            fmt.Printf("Received message: topic=%s, payload=%s\n", topic, string(payload))
        }),
    )
    if err != nil {
        log.Fatalf("MQTT connection failed: %v", err)
    }
    defer mqttClient.Close()

    // Register the subscription over HTTP (after the MQTT connection is up),
    // otherwise the broker pushes no market data.
    _, err = streaming.NewService(client).Subscribe(ctx, &streaming.SubscribeRequest{
        SessionID: sessionID,
        Symbols:   []string{"AAPL", "TSLA"},
        Category:  "US_STOCK",
        SubTypes:  []string{"QUOTE", "SNAPSHOT", "TICK"},
    })
    if err != nil {
        log.Fatalf("Subscribe failed: %v", err)
    }

    // Keep running...
}
```

### gRPC Trade Event Subscription

```go
import "github.com/webull-inc/webull-openapi-go-sdk/events"

func subscribeTradeEvents(client *webull.Client) {
    // Trade-event channels and MQTT streaming need no Init / 2FA token.
    grpcClient, err := events.NewGRPCClient(client)
    if err != nil {
        log.Fatalf("gRPC connection failed: %v", err)
    }
    defer grpcClient.Close()

    // Subscribe types (order / position / option) are sent as a bitmask 7
    // automatically — no need to set one.
    eventCh, err := grpcClient.Subscribe(context.Background(), &events.SubscribeRequest{
        Accounts: []string{"account-id"},
    })
    if err != nil {
        log.Fatalf("Subscription failed: %v", err)
    }

    for event := range eventCh {
        fmt.Printf("Event: Type=%d, Order=%s, Status=%s\n",
            event.Envelope.EventType, event.ClientOrderID, event.OrderStatus)
        // envelope.eventType: 1024=Order, 1028=Position, 1032=Option
    }
}
```

## Advanced Configuration

### Runtime Options

```go
runtimeOpts := webull.NewRuntimeOptions().
    WithConnectTimeout(5 * time.Second).
    WithReadTimeout(10 * time.Second).
    WithMaxIdleConns(10).
    WithProxy(webull.ProxyHTTP, "proxy.example.com:8080")

client := webull.NewClient(appKey, appSecret, region,
    webull.WithRuntimeOptions(runtimeOpts),
)
```

### Auto Retry

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithAutoRetry(3), // Max 3 retries
)

// Or custom retry policy
policy := webull.NewRetryPolicy(
    webull.DefaultRetryCondition{},
    webull.NewExponentialBackoff(time.Second, 30*time.Second),
    webull.WithMaxRetries(5),
)
client := webull.NewClient(appKey, appSecret, region,
    webull.WithRetryPolicy(policy),
)
```

`WithAutoRetry(n)` / `WithMaxRetries(n)` retry up to `n` times after the first attempt, and every retry is re-signed with a fresh nonce and timestamp. A `Retry-After` header on 429/503 responses is honored (capped at 60s).

By default only idempotent methods (GET, PUT, DELETE, ...) are retried on network errors (including client and transport timeouts) and 5xx; a request whose own `context` was canceled or expired is never retried. Non-idempotent requests such as `POST` (e.g. placing an order) are retried only when the request provably was not processed (connection dial failure, HTTP 429). To retry them on every failure, opt in explicitly and make sure the endpoint is idempotent (e.g. a fixed `client_order_id`):

```go
policy := webull.NewRetryPolicy(
    webull.DefaultRetryCondition{RetryNonIdempotent: true},
    webull.NewExponentialBackoff(time.Second, 30*time.Second),
    webull.WithMaxRetries(3),
)
```

### Logging Configuration

By default the HTTP client is silent: it uses a no-op logger and emits no output.
Opt in to logging with `WithLogLevel` or inject your own logger with
`WithLogger`. The 2FA token manager, gRPC trade events and MQTT streaming log
through that same logger; if you do not set one, they report warnings and
errors (for example "stream disconnected, reconnecting") on stderr.

```go
// Set log level
client := webull.NewClient(appKey, appSecret, region,
    webull.WithLogLevel(webull.LogLevelDebug),
)

// Custom log output
logger := webull.NewLoggerWithWriter("my-app", os.Stdout, webull.LogLevelInfo)
client := webull.NewClient(appKey, appSecret, region,
    webull.WithLogger(logger),
)
```

### Custom Endpoint

Every region has built-in production endpoints. To use a different gateway,
override the host of each module you need:

| Module | Default host (US) | Used by |
|--------|-------------------|---------|
| `ModuleAPI` | `api.webull.com` | Authentication / 2FA token, accounts, assets, orders, activities, `/trade/*`, streaming subscribe/unsubscribe |
| `ModuleQuotes` | `data-api.webull.com` | All market data HTTP queries (`quotes`), instrument lookups (`instrument`, except `GetTradeInstrumentDetail`), MQTT broker (`streaming`) |
| `ModuleEvents` | `events-api.webull.com` | Trade-event push over gRPC and SSE (`events`) |

The modules are independent: overriding one does not change the others.

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithEndpoint(webull.ModuleAPI, "api.example.com"),
    webull.WithEndpoint(webull.ModuleQuotes, "quotes.example.com"),
    webull.WithEndpoint(webull.ModuleEvents, "events.example.com"),
)
```

## API Coverage

Each method documents the regions where its endpoint is available; the SDK
does not check the region itself (see [Error Handling](#error-handling)).

### Account APIs
- Get account list, balance and positions
- Get position details (JP only)

### Activity APIs
- Cash activities (US only)
- Transfer activities and transfer activity detail (US only)

### Order APIs
- Preview, place, replace and cancel orders (including option orders)
- Batch place order (US only)
- Get order detail, order history and open orders
- Get order executions (HK only)
- Get trade calendar

### Instrument APIs
- Stock, crypto, futures and option contract instruments
- Futures products and product classes
- Event contract categories, series, events and markets
- Trade instrument detail

### Market Data APIs
- Stocks: bars (including batch), snapshots, depth quotes, ticks, footprint
- Stock NOII (US only), EOD bars and corporate actions (JP only)
- Crypto: bars and snapshots
- Futures: bars, snapshots, depth, ticks and footprint
- Options: bars, snapshots and ticks
- Event contracts: snapshots, depth, ticks and bars
- Fundamentals: company profile, analyst ratings and target prices, financial statements, funds, institutional and insider holdings, earnings / dividend / economic calendars
- News search and stock news, community posts and comments
- Screeners: gainers and losers, most active, high dividend, 52-week high and low, market sectors, fear and greed index, unusual activities
- Watchlists

### Real-time Streaming
- MQTT market data subscription
- Trade event subscription over gRPC or SSE

## Dependencies

The SDK has three direct dependencies; everything else uses the Go standard
library. Transitive dependencies and their licenses are listed in `NOTICE` and
`licenses/`.

| Dependency | Purpose | License |
|------------|---------|---------|
| github.com/eclipse/paho.mqtt.golang | MQTT market data client | Apache 2.0 |
| google.golang.org/grpc | gRPC trade event streaming | Apache 2.0 |
| google.golang.org/protobuf | Protobuf serialization | Apache 2.0 |

## Project Structure

```
webull-openapi-go-sdk/
├── webull/           # Core module (Client, signing, config, retry, logging)
├── auth/             # Authentication APIs
├── account/          # Account APIs
├── activity/         # Cash / transfer activity APIs (US)
├── order/            # Order APIs
├── instrument/       # Instrument APIs
├── quotes/           # Market data APIs
├── streaming/        # MQTT real-time quotes
├── events/           # gRPC / SSE trade events
├── proto/            # Protobuf definitions
└── samples/          # Example code
```

## Examples

Complete, runnable example code lives in the [`samples/`](./samples/) directory. Copy `.env.example` to `.env`, fill in your credentials, and every sample runs directly:

```bash
cp .env.example .env   # then replace your_app_key / your_app_secret / region_id / account_id

go run ./samples/account      # token, account list, balance, positions, activities
go run ./samples/data         # instruments + stock/crypto/futures/option/event quotes, fundamentals, news, community, funds
go run ./samples/data_streaming  # MQTT real-time quotes
go run ./samples/order        # preview / place / batch / replace / cancel + order queries
go run ./samples/screener     # rank lists, market sentiment, sector rankings
go run ./samples/trade-events      # gRPC trade events
go run ./samples/trade-events-sse  # trade events over the SSE channel
go run ./samples/watchlist    # watchlist CRUD and instruments
```

- `samples/account/` - Account query examples (balance, positions, activities)
- `samples/data/` - Market data examples (quotes by asset class, fundamentals, news, community, funds)
- `samples/data_streaming/` - Real-time quotes over MQTT
- `samples/order/` - Order operation examples (place/preview/batch/replace/cancel + history)
- `samples/screener/` - Screener examples (rankings, sectors, sentiment)
- `samples/trade-events/` - Trade events over gRPC
- `samples/trade-events-sse/` - Trade events over the SSE channel
- `samples/watchlist/` - Watchlist examples

Each sample carries a placeholder credential
block at the top — fill it in to run the sample standalone, or leave it as
`<...>` and the values are read from `.env`:

```go
const (
	optionalApiEndpoint = "<api_endpoint>"
	yourAppKey          = "<your_app_key>"
	yourAppSecret       = "<your_app_secret>"
	regionId            = "<region_id>" // hk or us
	accountId           = "<your_account_id>"
)
```

Samples mechanically discover IDs where possible (instrument ID from the
instrument list, sector ID from the sector ranking, news/post IDs from list
calls); endpoints that would create real content (post creation, comments) are
provided as commented-out snippets so nothing is modified accidentally.

## Error Handling

SDK provides structured error types:

```go
import "errors"

accounts, err := account.NewService(client).GetAccountList(ctx)
if err != nil {
    // Non-2xx response from the API.
    var apiErr *webull.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API Error: status=%d, code=%s, message=%s\n",
            apiErr.HTTPStatus, apiErr.ErrorCode, apiErr.Message)
    }

    // Classify by error category.
    if errors.Is(err, webull.ErrRateLimited) {
        fmt.Println("rate limited, retry later")
    }

    // A required request parameter is missing.
    var valErr *webull.ValidationError
    if errors.As(err, &valErr) {
        fmt.Printf("Validation error: field=%s, message=%s\n", valErr.Field, valErr.Message)
    }
}
_ = accounts
```

Each method documents the regions where its endpoint is available. The SDK does
not check the region on the client side; a region that does not support the
endpoint is rejected by the server and surfaces as an `APIError`.

## 2FA Token Management

Trading (account / order) calls require `Init` when the account has 2FA enabled; the SDK automatically manages the token lifecycle:

```go
// Initialization will automatically detect and handle 2FA
if err := client.Init(context.Background()); err != nil {
    log.Fatalf("Initialization failed: %v", err)
}
```

The token is obtained during `Init` and is not refreshed in the background. If requests start failing with an authentication error, for example after the token expires, call `client.Init(ctx)` again.

Token configuration options:

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithTokenDir("/path/to/token"),      // Token storage directory
    webull.WithPollInterval(10 * time.Second),  // Polling interval
    webull.WithPollTimeout(600 * time.Second),  // Polling timeout
)
```

Or configure via environment variable:

```bash
export WEBULL_OPENAPI_TOKEN_DIR=/path/to/token
```

## License

This project is licensed under the Apache 2.0 License. See [LICENSE](./LICENSE) file for details.

## Support

For questions, please contact Webull OpenAPI support team or submit an Issue.
