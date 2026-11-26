# Webull OpenAPI Go SDK User Guide

This document provides a detailed usage guide for the Webull OpenAPI Go SDK, including installation, configuration, usage of each module, and best practices.

---

## Table of Contents

1. [Prerequisites](#1-prerequisites)
2. [Installation](#2-installation)
3. [Quick Start](#3-quick-start)
4. [Client Configuration](#4-client-configuration)
5. [Account API](#5-account-api)
6. [Order API](#6-order-api)
7. [Instrument API](#7-instrument-api)
8. [Quotes API](#8-quotes-api)
9. [Options API](#9-options-api)
10. [Real-Time Quotes Subscription (MQTT)](#10-real-time-quotes-subscription-mqtt)
11. [Trade Event Push (gRPC and SSE)](#11-trade-event-push)
12. [Error Handling](#12-error-handling)
13. [Logging Configuration](#13-logging-configuration)
14. [Retry Mechanism](#14-retry-mechanism)
15. [Proxy and SSL Configuration](#15-proxy-and-ssl-configuration)
16. [Best Practices](#16-best-practices)

---

## 1. Prerequisites

### 1.1 System Requirements

- Go 1.26 or higher
- Network access to Webull OpenAPI services

### 1.2 Obtaining App Key and App Secret

Generate application credentials on the Webull website:

| Broker | Link |
|--------|------|
| Webull HK | https://www.webull.hk/open-api |
| Webull US | https://www.webull.com/center#openApiManagement |
| Webull JP | https://www.webull.co.jp/center/openapi/manage |
| Webull SG | https://www.webull.com.sg/open-api-management |
| Webull TH | https://www.webull.co.th/open-api-management |
| Webull AU | https://www.webull.com.au/open-api-management |

The SDK supports 12 regions: `us`, `hk`, `jp`, `sg`, `th`, `au`, `my`, `uk`, `br`, `mx`, `za` and `eu`
(the `webull.RegionUS`, `webull.RegionHK`, ... constants). Which regions you can actually use
depends on the brokerage account behind your app key.

---

## 2. Installation

```bash
go get github.com/webull-inc/webull-openapi-go-sdk
```

---

## 3. Quick Start

### 3.1 Configure Credentials

The samples read credentials either from constants at the top of each sample file
or, when those are left as `<...>` placeholders, from a `.env` file at the project
root. To use `.env`, copy the template and replace the placeholder values with your
own credentials. The real `.env` is git-ignored so your credentials are never committed.

```bash
cp .env.example .env
```

```
your_app_key = "<your_app_key>"
your_app_secret = "<your_app_secret>"
region_id = "<region_id>"            # one of: us, hk, jp, sg, th, au, my, uk, br, mx, za, eu
optional_api_endpoint = "<api_endpoint>"
account_id = "<your_account_id>"
```

### 3.2 Minimal Example

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func main() {
    // Create client (replace the placeholders with your own credentials)
    client := webull.NewClient(
        "<your_app_key>",
        "<your_app_secret>",
        webull.RegionHK,
    )

    // Initialize (handles 2FA)
    if err := client.Init(context.Background()); err != nil {
        log.Fatalf("Initialization failed: %v", err)
    }

    fmt.Println("SDK initialized successfully!")
}
```

### 3.3 Running Samples

Each sample lives in its own directory under `samples/`. Fill in the constants at the top of the
sample file, or leave the `<...>` placeholders to fall back to the project-root `.env`, then run it
with `go run ./samples/<dir>`:

```bash
go run ./samples/account
go run ./samples/order
go run ./samples/data
```

Available samples: `account`, `data`, `order`, `screener`, `watchlist`, `data_streaming`,
`trade-events` (gRPC) and `trade-events-sse`.

---

## 4. Client Configuration

### 4.1 Basic Configuration

```go
client := webull.NewClient(
    "your-app-key",
    "your-app-secret",
    webull.RegionHK, // Any supported region: RegionUS, RegionHK, RegionJP, RegionSG, ...
)
```

### 4.2 Custom Endpoint

Every region has built-in production endpoints. To use a different gateway,
override the host of each module you need:

| Module | Default host (US) | Used by |
|--------|-------------------|---------|
| `ModuleAPI` | `api.webull.com` | Authentication / 2FA token, accounts, assets, orders, activities, `/trade/*`, streaming subscribe/unsubscribe |
| `ModuleQuotes` | `data-api.webull.com` | All market data HTTP queries (`quotes`), instrument lookups (`instrument`, except `GetTradeInstrumentDetail`), MQTT broker (`streaming`) |
| `ModuleEvents` | `events-api.webull.com` | Trade-event push over gRPC and SSE (`events`) |

The modules are independent: overriding one does not change the others.

```go
client := webull.NewClient(appKey, appSecret, webull.RegionHK,
    webull.WithEndpoint(webull.ModuleAPI, "api.example.com"),
    webull.WithEndpoint(webull.ModuleQuotes, "quotes.example.com"),
    webull.WithEndpoint(webull.ModuleEvents, "events.example.com"),
)
```

### 4.3 User ID Configuration

```go
client := webull.NewClient(appKey, appSecret, webull.RegionHK,
    webull.WithUserID("your-user-id"),
)
```

### 4.4 2FA Token Configuration

```go
client := webull.NewClient(appKey, appSecret, webull.RegionHK,
    webull.WithTokenDir("/path/to/token"),       // Token storage directory
    webull.WithPollInterval(10 * time.Second),   // Polling interval
    webull.WithPollTimeout(600 * time.Second),   // Polling timeout
)
```

Or via environment variables:

```bash
export WEBULL_OPENAPI_TOKEN_DIR=/path/to/token
```

The token is saved to `token.txt` in the `conf` directory by default (relative to the working directory).
Change the directory with `webull.WithTokenDir` or the `WEBULL_OPENAPI_TOKEN_DIR` environment variable.

### 4.5 HTTP Client Configuration

```go
client := webull.NewClient(appKey, appSecret, webull.RegionHK,
    webull.WithHTTPClient(&http.Client{
        Timeout: 30 * time.Second,
    }),
)
```

---

## 5. Account API

> Note: the SDK does not check region availability on the client side. The "Supported regions" noted for
> some methods describe where the server accepts the call; elsewhere the server rejects it and the SDK
> returns a `*webull.APIError`.
>
> The code snippets below assume `import "github.com/webull-inc/webull-openapi-go-sdk/webull"` where
> `webull.Category*` constants are used.

### 5.1 Query Account List

```go
import "github.com/webull-inc/webull-openapi-go-sdk/account"

svc := account.NewService(client)

accounts, err := svc.GetAccountList(ctx)
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, a := range accounts {
    fmt.Printf("Account ID: %s, Type: %s, Label: %s\n", 
        a.AccountID, a.AccountType, a.AccountLabel)
}
```

### 5.2 Query Account Balance

```go
balance, err := svc.GetBalance(ctx, accountID)
if err != nil {
    log.Fatalf("Balance query failed: %v", err)
}

fmt.Printf("Total Assets: %s\n", balance.TotalNetLiquidationValue)
fmt.Printf("Cash: %s\n", balance.TotalCash)
fmt.Printf("Position Market Value: %s\n", balance.TotalMarketValue)
```

### 5.3 Query Account Positions

```go
positions, err := svc.GetPositions(ctx, accountID)
if err != nil {
    log.Fatalf("Position query failed: %v", err)
}

for _, p := range positions {
    fmt.Printf("Symbol: %s, Quantity: %s, Cost: %s, Market Value: %s\n",
        p.Symbol, p.Quantity, p.CostPrice, p.MarketValue)
}
```

### 5.4 Query Position Details (JP Region Only)

Uses cursor pagination. Echo the returned `PaginationKey` to fetch the next page.

```go
page, err := svc.ListPositionDetails(ctx, account.PositionDetailsRequest{
    AccountID:    accountID,
    InstrumentID: instrumentID,
})
if err != nil {
    log.Fatalf("Details query failed: %v", err)
}

for _, d := range page.Data {
    fmt.Printf("Instrument: %s, Quantity: %s, AvgPrice: %s\n",
        d.InstrumentID, d.Quantity, d.AveragePrice)
}
// page.PaginationKey -> pass back in the next request if page.HasNext()
```

### 5.5 Query Account Activities (US Region Only)

```go
import "github.com/webull-inc/webull-openapi-go-sdk/activity"

actSvc := activity.NewService(client)

// Cash activities (cursor pagination)
cash, err := actSvc.ListCashActivities(ctx, activity.CashActivitiesRequest{
    AccountID: accountID,
})

// Transfer activities (summary) + detail
transfers, err := actSvc.ListTransferActivities(ctx, activity.TransferActivitiesRequest{
    AccountID: accountID,
})
detail, err := actSvc.GetTransferActivityDetail(ctx, accountID, transferID)
```

---

## 6. Order API

### 6.1 Preview Order

```go
import "github.com/webull-inc/webull-openapi-go-sdk/order"

svc := order.NewService(client)

previewResp, err := svc.PreviewOrder(ctx, &order.PreviewOrderRequest{
    AccountID: accountID,
    NewOrders: []order.TradeOrderItem{
        {
            Symbol:        "AAPL",
            InstrumentType: "EQUITY",
            Market:        "US",
            OrderType:     "LIMIT",
            LimitPrice:    "150.00",
            Quantity:      "100",
            Side:          "BUY",
            TimeInForce:   "DAY",
        },
    },
})
if err != nil {
    log.Fatalf("Preview failed: %v", err)
}

fmt.Printf("Estimated Cost: %s, Fee: %s, Currency: %s\n",
    previewResp.EstimatedCost, previewResp.EstimatedTransactionFee, previewResp.Currency)
```

### 6.2 Place Order

```go
clientOrderID := fmt.Sprintf("order-%d", time.Now().UnixNano())

placeResp, err := svc.PlaceOrder(ctx, &order.PlaceOrderRequest{
    AccountID: accountID,
    NewOrders: []order.TradeOrderItem{
        {
            ClientOrderID:  clientOrderID,
            Symbol:         "AAPL",
            InstrumentType: "EQUITY",
            Market:         "US",
            OrderType:      "LIMIT",
            LimitPrice:     "150.00",
            Quantity:       "100",
            Side:           "BUY",
            TimeInForce:    "DAY",
        },
    },
})
if err != nil {
    log.Fatalf("Place order failed: %v", err)
}

fmt.Printf("Order ID: %s\n", placeResp.ClientOrderID)
```

### 6.3 Batch Place Order (US Region Only)

```go
batchResp, err := svc.BatchPlaceOrder(ctx, &order.BatchPlaceOrderRequest{
    AccountID: accountID,
    BatchOrders: []order.TradeOrderItem{
        {Symbol: "AAPL", Quantity: "100", /* ... */},
        {Symbol: "TSLA", Quantity: "50", /* ... */},
    },
})
if err != nil {
    log.Fatalf("Batch place order failed: %v", err)
}

for _, r := range batchResp.BatchOrders {
    fmt.Printf("Order: %s, OrderID: %s, Error: %s\n", r.ClientOrderID, r.OrderID, r.Message)
}
```

### 6.4 Replace Order

```go
replaceResp, err := svc.ReplaceOrder(ctx, &order.ReplaceOrderRequest{
    AccountID: accountID,
    ModifyOrders: []order.TradeOrderItem{
        {
            ClientOrderID: clientOrderID,
            Quantity:      "200",
            LimitPrice:    "155.00",
        },
    },
})
if err != nil {
    log.Fatalf("Replace order failed: %v", err)
}
```

### 6.5 Cancel Order

```go
cancelResp, err := svc.CancelOrder(ctx, &order.CancelOrderRequest{
    AccountID:     accountID,
    ClientOrderID: clientOrderID,
})
if err != nil {
    log.Fatalf("Cancel order failed: %v", err)
}
```

### 6.6 Query Order Detail

```go
detail, err := svc.GetOrderDetail(ctx, accountID, clientOrderID)
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, o := range detail.Orders {
    fmt.Printf("Order: %s, Status: %s, Filled: %s/%s\n",
        o.ClientOrderID, o.Status, o.FilledQuantity, o.TotalQuantity)
}
```

### 6.7 Query Order History (cursor pagination)

```go
page, err := svc.ListOrderHistory(ctx, order.OrderHistoryRequest{
    AccountID: accountID,
    StartTime: "2026-01-01",
    EndTime:   "2026-02-01",
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, oh := range page.Data {
    fmt.Printf("Order: %s, ComboType: %s, Orders: %d\n",
        oh.ClientOrderID, oh.ComboType, len(oh.Orders))
}
// page.PaginationKey -> pass back if page.HasNext()
```

### 6.8 Query Open Orders (cursor pagination)

```go
page, err := svc.ListOpenOrders(ctx, order.OpenOrdersRequest{
    AccountID: accountID,
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, oh := range page.Data {
    fmt.Printf("Open Order: %s, ComboType: %s, Orders: %d\n",
        oh.ClientOrderID, oh.ComboType, len(oh.Orders))
}
```

### 6.9 Query Order Executions (HK Region Only, cursor pagination)

```go
page, err := svc.ListOrderExecutions(ctx, order.OrderExecutionsRequest{
    AccountID: accountID,
    StartDate: "2026-01-01",
    EndDate:   "2026-02-01",
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, e := range page.Data {
    fmt.Printf("Execution: %s, Order: %s, Price: %s, Qty: %s\n",
        e.ExecutionID, e.ClientOrderID, e.FilledPrice, e.FilledQuantity)
}
```

---

## 7. Instrument API

### 7.1 Stock Instrument Query

```go
import "github.com/webull-inc/webull-openapi-go-sdk/instrument"

svc := instrument.NewService(client)

stocks, err := svc.ListStockInstruments(ctx, instrument.StockInstrumentsRequest{
    Category: webull.CategoryUSStock,
    Symbols:  "AAPL,TSLA,MSFT",
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, s := range stocks.Data {
    fmt.Printf("Symbol: %s, Name: %s, Exchange: %s\n",
        s.Symbol, s.Name, s.ExchangeCode)
}
// stocks.PaginationKey -> pass back if stocks.HasNext()
```

### 7.2 Crypto Instrument Query

```go
cryptos, err := svc.ListCryptoInstruments(ctx, instrument.CryptoInstrumentsRequest{
    Category: webull.CategoryUSCrypto,
    Symbols:  "BTCUSD,ETHUSD",
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, c := range cryptos.Data {
    fmt.Printf("Symbol: %s, Name: %s\n", c.Symbol, c.Name)
}
```

### 7.3 Futures Contract Query

```go
futures, err := svc.GetFuturesInstruments(ctx, instrument.FuturesInstrumentsRequest{
    Category: webull.CategoryUSFutures,
    Symbols:  "ES,NQ",
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}

for _, f := range futures {
    fmt.Printf("Contract: %s, Month: %s, Exchange: %s\n",
        f.Symbol, f.ContractMonth, f.ExchangeCode)
}
```

### 7.4 Futures Product Query

```go
products, err := svc.GetFuturesProducts(ctx, instrument.FuturesProductsRequest{
    Category: webull.CategoryUSFutures,
})
if err != nil {
    log.Fatalf("Query failed: %v", err)
}
```

### 7.5 Event Contract Query

```go
// Event categories
categories, err := svc.GetEventCategories(ctx)

// Event series (cursor pagination)
series, err := svc.ListEventSeries(ctx, instrument.EventSeriesRequest{
    Category: webull.CategoryUSEvent,
})
// use series.Data / series.PaginationKey

// Events
events, err := svc.GetEventEvents(ctx, instrument.EventEventsRequest{
    SeriesSymbol: "SERIES-001",
})

// Event markets (cursor pagination)
markets, err := svc.ListEventInstruments(ctx, instrument.EventMarketsRequest{
    SeriesSymbol: "SERIES-001",
})
// use markets.Data / markets.PaginationKey

// Option contracts (cursor pagination)
contracts, err := svc.ListOptionContracts(ctx, instrument.OptionContractsRequest{
    UnderlyingSymbols: "AAPL",
})

// Trade-side instrument detail
inst, err := svc.GetTradeInstrumentDetail(ctx, instrumentID)
```

---

## 8. Quotes API

### 8.1 Stock Quotes

```go
import "github.com/webull-inc/webull-openapi-go-sdk/quotes"

svc := quotes.NewService(client)

// Batch candlestick bars (the single-symbol bars endpoint is removed in v3;
// use batch bars for one or multiple symbols)
batchBars, err := svc.GetStockBatchBars(ctx, quotes.StockBatchBarsRequest{
    Symbols:  "AAPL,TSLA,MSFT",
    Category: webull.CategoryUSStock,
    Timespan: "D1",
    Count:    10,
})

// Snapshots
snapshots, err := svc.GetStockSnapshots(ctx, quotes.StockSnapshotRequest{
    Symbols:  "AAPL,TSLA",
    Category: webull.CategoryUSStock,
})

// Level 2 quotes
quote, err := svc.GetStockQuotes(ctx, quotes.StockQuotesRequest{
    Symbol:   "AAPL",
    Category: webull.CategoryUSStock,
    Depth:    5,
})

// Tick-by-tick trades
ticks, err := svc.GetStockTicks(ctx, quotes.StockTickRequest{
    Symbol:   "AAPL",
    Category: webull.CategoryUSStock,
    Count:    100,
})

// Footprint data
footprints, err := svc.GetStockFootprint(ctx, quotes.StockFootprintRequest{
    Symbols:  "AAPL",
    Category: webull.CategoryUSStock,
    Timespan: "M5",
    Count:    10,
})
```

### 8.2 Crypto Quotes

```go
// Candlestick bars
cryptoBars, err := svc.GetCryptoBars(ctx, quotes.CryptoBarsRequest{
    Symbols:  "BTCUSD",
    Category: webull.CategoryUSCrypto,
    Timespan: "D1",
})

// Snapshots
cryptoSnapshots, err := svc.GetCryptoSnapshots(ctx, quotes.CryptoSnapshotRequest{
    Symbols:  "BTCUSD,ETHUSD",
    Category: webull.CategoryUSCrypto,
})
```

### 8.3 Futures Quotes

```go
// Candlestick bars
futuresBars, err := svc.GetFuturesBars(ctx, quotes.FuturesBarsRequest{
    Symbols:  "ES",
    Category: webull.CategoryUSFutures,
    Timespan: "D1",
})

// Snapshots
futuresSnapshots, err := svc.GetFuturesSnapshots(ctx, quotes.FuturesSnapshotRequest{
    Symbols:  "ES,NQ",
    Category: webull.CategoryUSFutures,
})

// Depth
futuresDepth, err := svc.GetFuturesDepth(ctx, quotes.FuturesDepthRequest{
    Symbol:   "ES",
    Category: webull.CategoryUSFutures,
    Depth:    5,
})

// Tick-by-tick
futuresTicks, err := svc.GetFuturesTicks(ctx, quotes.FuturesTickRequest{
    Symbol:   "ES",
    Category: webull.CategoryUSFutures,
    Count:    100,
})
```

### 8.4 Event Contract Quotes

```go
// Snapshots
eventSnapshots, err := svc.GetEventSnapshots(ctx, quotes.EventSnapshotRequest{
    Symbols:  "EVENT-001",
    Category: webull.CategoryUSEvent,
})

// Depth
eventDepth, err := svc.GetEventDepth(ctx, quotes.EventDepthRequest{
    Symbol:   "EVENT-001",
    Category: webull.CategoryUSEvent,
})

// Tick-by-tick
eventTicks, err := svc.GetEventTicks(ctx, quotes.EventTickRequest{
    Symbol:   "EVENT-001",
    Category: webull.CategoryUSEvent,
})

// Candlestick bars
eventBars, err := svc.GetEventBars(ctx, quotes.EventBarsRequest{
    Symbols:  "EVENT-001",
    Category: webull.CategoryUSEvent,
    Timespan: "D1",
})
```

---

## 9. Options API

### 9.1 Options Quotes

```go
// Option candlestick bars
optionBars, err := svc.GetOptionBars(ctx, quotes.OptionBarsRequest{
    Symbols:  "OPTION-001",
    Category: webull.CategoryUSOption,
    Timespan: "D1",
})

// Option snapshots
optionSnapshots, err := svc.GetOptionSnapshots(ctx, quotes.OptionSnapshotRequest{
    Symbols:  "OPTION-001,OPTION-002",
    Category: webull.CategoryUSOption,
})

// Option tick-by-tick
optionTicks, err := svc.GetOptionTicks(ctx, quotes.OptionTickRequest{
    Symbol:   "OPTION-001",
    Category: webull.CategoryUSOption,
})
```

### 9.2 Options Trading

In v3 the standalone option-order endpoints are removed. Option orders are placed
through the unified order endpoints (`PreviewOrder` / `PlaceOrder` / `ReplaceOrder`
/ `CancelOrder`) by providing legs with `InstrumentType: "OPTION"`.

```go
orderSvc := order.NewService(client)

placeResp, err := orderSvc.PlaceOrder(ctx, &order.PlaceOrderRequest{
    AccountID: accountID,
    NewOrders: []order.TradeOrderItem{
        {
            ClientOrderID:  clientOrderID,
            ComboType:      "NORMAL",
            OrderType:      "LIMIT",
            LimitPrice:     "5.00",
            Quantity:       "10",
            Side:           "BUY",
            TimeInForce:    "DAY",
            Legs: []order.OrderLeg{
                {
                    Side:             "BUY",
                    Quantity:         "10",
                    Market:           "US",
                    InstrumentType:   "OPTION",
                    Symbol:           "AAPL250101C00150000",
                    StrikePrice:      "150.00",
                    OptionExpireDate: "2026-01-01",
                    OptionType:       "CALL",
                },
            },
        },
    },
})
if err != nil {
    log.Fatalf("Place option order failed: %v", err)
}
fmt.Printf("Order ID: %s\n", placeResp.ClientOrderID)
```

---

## 10. Real-Time Quotes Subscription (MQTT)

### 10.1 Subscribe to Quotes

The SDK derives the MQTT username/password from the app key, so only a
session ID is needed. The flow is:
connect MQTT first, then register the subscription over HTTP (the gateway
rejects HTTP subscribes for sessions without a live MQTT connection).

```go
import "github.com/webull-inc/webull-openapi-go-sdk/streaming"

sessionID := "<unique_session_id>" // e.g. a UUID, unique per connection

// 1. Establish the MQTT connection (TLS on port 1883 by default)
mqttClient, err := streaming.NewMQTTClient(client, &streaming.MQTTCredentials{
    SessionID: sessionID,
}, streaming.WithMQTTOnMessage(func(topic string, payload []byte) {
    fmt.Printf("Message received: topic=%s, payload=%s\n", topic, string(payload))
}))
if err != nil {
    log.Fatalf("MQTT connection failed: %v", err)
}
defer mqttClient.Close()

// 2. Register the subscription over HTTP (trading API host, x-version: v3)
_, err = streaming.NewService(client).Subscribe(ctx, &streaming.SubscribeRequest{
    SessionID: sessionID,
    Symbols:   []string{"AAPL", "TSLA"},
    Category:  webull.CategoryUSStock,
    SubTypes:  []string{"QUOTE", "SNAPSHOT", "TICK"}, // uppercase
})
if err != nil {
    log.Fatalf("Subscribe failed: %v", err)
}

// 3. Keep running
select {}
```

### 10.2 Unsubscribe

```go
_, err := streaming.NewService(client).Unsubscribe(ctx, &streaming.UnsubscribeRequest{
    SessionID:      sessionID,
    UnsubscribeAll: true,
})
```

---

## 11. Trade Event Push

Trade-event pushes (gRPC and SSE) only require app-key signing; no
`Init` / 2FA token is needed. One app key can hold only one active subscription across
the two channels.

### 11.1 Subscribe to Trade Events (gRPC)

```go
import "github.com/webull-inc/webull-openapi-go-sdk/events"

grpcClient, err := events.NewGRPCClient(client)
if err != nil {
    log.Fatalf("gRPC connection failed: %v", err)
}
defer grpcClient.Close()

// Subscribe to order status changes
// Subscribe types (order / position / option) are sent as a bitmask 7
// automatically.
eventCh, err := grpcClient.Subscribe(ctx, &events.SubscribeRequest{
    Accounts: []string{accountID},
})
if err != nil {
    log.Fatalf("Subscribe failed: %v", err)
}

// Receive events (envelope carries eventType 1024=Order / 1028=Position /
// 1032=Option)
for event := range eventCh {
    fmt.Printf("Event: Type=%d, Order=%s, Status=%s\n",
        event.Envelope.EventType, event.ClientOrderID, event.OrderStatus)
}
```


### 11.2 Subscribe via SSE

```go
import "github.com/webull-inc/webull-openapi-go-sdk/events"

// The SSE gateway differs from the trading API host; to use another gateway,
// override it with webull.WithEndpoint(webull.ModuleEvents, host).
sse, err := events.NewSSEClient(client)
if err != nil {
    log.Fatalf("NewSSEClient: %v", err)
}

sse.OnConnect(func(resp *events.SseSubscribeResponse) { log.Printf("subscribed: %s", resp.Payload) })
sse.OnEventsMessage(func(resp *events.SseSubscribeResponse) { fmt.Printf("event: %s\n", resp.Payload) })
sse.OnFatalError(func(resp *events.SseSubscribeResponse) bool {
    return false // stop; return true to keep reconnecting with backoff
})

// Blocks until the retry policy gives up or a fatal frame stops it.
if err := sse.Subscribe(ctx, []string{accountID}); err != nil {
    log.Fatalf("Subscribe: %v", err)
}
```

Note: one app key can hold only one active trade-event subscription across
the gRPC and SSE channels — run only one mode at a time.

---

## 12. Error Handling

### 12.1 Error Types

```go
var (
    apiErr *webull.APIError        // Non-2xx response from the API (HTTPStatus, ErrorCode, Message)
    valErr *webull.ValidationError // Missing or invalid request parameter (Field, Message)
)
```

The SDK does not validate regions on the client side. If a method is not available in your region, the
server rejects the call and the SDK returns a `*webull.APIError`.

### 12.2 Error Checking

```go
accounts, err := account.NewService(client).GetAccountList(ctx)
if err != nil {
    var apiErr *webull.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API Error: HTTP=%d, Code=%s, Message=%s\n",
            apiErr.HTTPStatus, apiErr.ErrorCode, apiErr.Message)
        // Match by HTTP status category
        if errors.Is(err, webull.ErrRateLimited) {
            fmt.Println("Rate limited, slow down")
        }
        return
    }

    var valErr *webull.ValidationError
    if errors.As(err, &valErr) {
        fmt.Printf("Validation Error: Field=%s, Message=%s\n",
            valErr.Field, valErr.Message)
        return
    }

    fmt.Printf("Unknown error: %v\n", err)
    return
}
fmt.Printf("Got %d accounts\n", len(accounts))
```

### 12.3 Error Codes

The following `webull.ErrorCode` values can be matched with `errors.Is`.

A `*webull.APIError` (an HTTP error response) matches the category of its HTTP status:

| ErrorCode | HTTP status |
|-----------|-------------|
| `webull.ErrAuthFailed` | 401 |
| `webull.ErrTokenInvalid` | 403 |
| `webull.ErrRateLimited` | 429 |
| `webull.ErrServiceUnavailable` | 503 |
| `webull.ErrServerError` | other 5xx |
| `webull.ErrInvalidRequest` | other 4xx |

The server's own error code is available as `apiErr.ErrorCode`.

A `*webull.ValidationError` (a request rejected by the SDK before it is sent) matches:

| ErrorCode | When |
|-----------|------|
| `webull.ErrMissingParameter` | A required field is empty |
| `webull.ErrInvalidParameter` | A field is missing or has an invalid value |

Other failures, such as network errors, timeouts, context cancellation and 2FA polling
timeouts, are returned as wrapped Go errors and do not match any `ErrorCode`. Check them
with the standard library instead, for example `errors.Is(err, context.DeadlineExceeded)`
or `errors.As(err, new(net.Error))`.

---

## 13. Logging Configuration

### 13.1 Set Log Level

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithLogLevel(webull.LogLevelDebug),
)
```

Log levels:
- `LogLevelDebug` - Debug information
- `LogLevelInfo` - General information
- `LogLevelWarn` - Warnings
- `LogLevelError` - Errors

By default no logger is configured. The HTTP client is then completely silent, while the token manager,
the gRPC / SSE trade-event clients and the MQTT client write JSON log lines at `WARN` level and above
to stderr. Once you set a logger with `webull.WithLogger` or `webull.WithLogLevel`, all of these
components use it instead.

### 13.2 Custom Logger

```go
// Output to file
file, _ := os.Create("sdk.log")
logger := webull.NewLoggerWithWriter("my-app", file, webull.LogLevelInfo)

client := webull.NewClient(appKey, appSecret, region,
    webull.WithLogger(logger),
)
```

### 13.3 Disable Logging

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithLogger(webull.NopLogger()),
)
```

---

## 14. Retry Mechanism

### 14.1 Enable Auto Retry

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithAutoRetry(3), // Maximum 3 retries
)
```

### 14.2 Custom Retry Policy

```go
// Custom retry condition: retry only when BOTH conditions allow it, i.e. the
// default idempotency/status rules AND fewer than 5 retries so far.
condition := webull.NewAndRetryCondition(
    webull.DefaultRetryCondition{},
    webull.MaxRetryCondition{MaxRetries: 5},
)

// Custom backoff strategy
backoff := webull.NewExponentialBackoff(time.Second, 30*time.Second)

// Create retry policy
policy := webull.NewRetryPolicy(condition, backoff,
    webull.WithMaxRetries(5),
)

client := webull.NewClient(appKey, appSecret, region,
    webull.WithRetryPolicy(policy),
)
```

`NewAndRetryCondition` retries only if every condition returns true, so `DefaultRetryCondition`'s protection (no retry of 4xx other than 429, and no blind retry of POST) is kept. Do not combine them with an OR combinator: `MaxRetryCondition` is true for the first retries regardless of method or status, so an OR would also retry 4xx responses and non-idempotent requests.

`WithMaxRetries(n)` is the number of retries after the first attempt (at most `n+1` requests). Each retry is re-signed with a fresh nonce and timestamp. A `Retry-After` header on 429/503 responses is honored when it is longer than the backoff delay (capped at 60s).

`DefaultRetryCondition` only retries idempotent methods (GET, HEAD, OPTIONS, PUT, DELETE, TRACE) on network errors and 5xx. Network errors include the HTTP client and transport timeouts (`http.Client.Timeout`, connect, TLS handshake and response header timeouts); a request whose own `context` was canceled or reached its deadline is never retried. For `POST` and other non-idempotent methods it retries only when the request was provably not processed: connection dial errors and HTTP 429. Set `DefaultRetryCondition{RetryNonIdempotent: true}` to retry them on every retryable failure.


---

## 15. Proxy and SSL Configuration

### 15.1 HTTP Proxy

```go
runtimeOpts := webull.NewRuntimeOptions().
    WithProxy(webull.ProxyHTTP, "proxy.example.com:8080")

client := webull.NewClient(appKey, appSecret, region,
    webull.WithRuntimeOptions(runtimeOpts),
)
```

### 15.2 SOCKS5 Proxy

```go
runtimeOpts := webull.NewRuntimeOptions().
    WithProxy(webull.ProxySOCKS5, "socks5.example.com:1080")
```

### 15.3 Custom CA / Ignore SSL Certificate (Test Environment Only)

To reach an endpoint that uses a private or self-signed CA, trust that CA and keep verification on.
`WithCustomCAs` verifies the server against the given CAs instead of the system root certificates (it replaces them, it does not add to them):

```go
runtimeOpts := webull.NewRuntimeOptions().
    WithCustomCAs(caCert) // *x509.Certificate
```

`WithIgnoreSSL(true)` turns certificate and hostname verification off entirely (insecure, for local testing only). It defaults to `false`, logs a warning when enabled, and must never be used in production:

```go
runtimeOpts := webull.NewRuntimeOptions().
    WithIgnoreSSL(true) // local testing only
```

### 15.4 Connection Pool Configuration

```go
runtimeOpts := webull.NewRuntimeOptions().
    WithMaxIdleConns(20).
    WithMaxConnsPerHost(10).
    WithIdleConnTimeout(60 * time.Second)
```

---

## 16. Best Practices

### 16.1 Credential Management

```
# Copy the template, then edit .env (git-ignored) with real values:
#   cp .env.example .env
your_app_key = "<your_app_key>"
your_app_secret = "<your_app_secret>"
region_id = "<region_id>"
optional_api_endpoint = "<api_endpoint>"
account_id = "<your_account_id>"
```

The samples fall back to this `.env` (via `samples/config`) when the constants at the top of a sample
file are left as `<...>` placeholders. The real `.env` is git-ignored; do not hardcode credentials in
source code you commit.

### 16.2 Context Timeout Control

```go
// Set request timeout
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

accounts, err := account.NewService(client).GetAccountList(ctx)
```

### 16.3 Error Handling

```go
// Always check errors
accounts, err := svc.GetAccountList(ctx)
if err != nil {
    // Handle based on error type
    var apiErr *webull.APIError
    if errors.As(err, &apiErr) {
        // Handle API error
    }
    return err
}
```

### 16.4 Resource Cleanup

```go
// MQTT client
mqttClient, err := streaming.NewMQTTClient(...)
if err != nil {
    return err
}
defer mqttClient.Close()

// gRPC client
grpcClient, err := events.NewGRPCClient(...)
if err != nil {
    return err
}
defer grpcClient.Close()
```

### 16.5 Concurrency Safety

```go
// Client is concurrency-safe and can be shared across multiple goroutines
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        _, err := svc.GetAccountList(ctx)
        // ...
    }()
}
wg.Wait()
```

### 16.6 Retry Strategy

```go
// Enable retry for idempotent operations
client := webull.NewClient(appKey, appSecret, region,
    webull.WithAutoRetry(3),
)

// POST requests (e.g., placing orders) are not retried on timeouts or 5xx by
// default. Opt in with DefaultRetryCondition{RetryNonIdempotent: true} only
// when a fixed client_order_id makes the request idempotent.
```

---

## Appendix

### A. Complete Examples

For complete example code, refer to the [`samples/`](../samples/) directory.

### B. API Reference

For detailed API documentation, see [pkg.go.dev](https://pkg.go.dev/github.com/webull-inc/webull-openapi-go-sdk).

### C. FAQ

**Q: What should I do if 2FA Token polling times out?**

A: Increase the timeout or check your network connection:

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithPollTimeout(600 * time.Second),
)
```

**Q: How do I switch regions?**

A: Create a new Client instance or initialize with a different region:

```go
hkClient := webull.NewClient(appKey, appSecret, webull.RegionHK)
usClient := webull.NewClient(appKey, appSecret, webull.RegionUS)
```

**Q: How do I debug requests?**

A: Enable debug logging:

```go
client := webull.NewClient(appKey, appSecret, region,
    webull.WithLogLevel(webull.LogLevelDebug),
)
```

---

## Support

For any issues, please contact the Webull OpenAPI support team or submit an Issue.
