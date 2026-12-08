# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.1]
### Market Data APIs
- Stock batch bars (`GetStockBatchBars`): add the optional `AdjustType` parameter (`NO_ADJ`, `PRE_ADJ`, `AFTER_ADJ`).
## [1.0.0]

Initial release of the Webull OpenAPI Go SDK.

### Client and transport

- HTTP client with automatic request signing (HMAC-SHA256, SHA256 body digest).
- Multi-region support for all 12 regions (US, HK, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU) with built-in production endpoints; any other gateway can be set per module with `WithEndpoint`. All HTTP API calls, including market data queries, use `ModuleAPI`; the MQTT broker uses `ModuleQuotes`; gRPC/SSE trade events use `ModuleEvents`.
- 2FA token management: `Client.Init` loads, creates, verifies and persists the access token, and keeps a token set with `Client.SetToken` when 2FA is disabled. The token is not refreshed in the background; call `Init` again after it expires.
- Retry mechanism with pluggable conditions and backoff (fixed, exponential, exponential + jitter):
  - Retries network errors (including client and transport timeouts), 429 and 5xx, and honors the `Retry-After` header (capped at 60s).
  - Only idempotent methods are retried by default; non-idempotent methods (e.g. `POST` order placement) are retried only when the request provably was not processed (dial error, 429). Opt in with `DefaultRetryCondition{RetryNonIdempotent: true}`.
  - `WithMaxRetries(n)` / `WithAutoRetry(n)` mean `n` retries after the first attempt.
  - Each retry is re-signed with a fresh nonce and timestamp; a request whose own context was canceled or expired is not retried.
- Runtime options for fine-grained HTTP configuration: connection/read timeouts, connection pool, TLS (custom CAs, client certificate, `WithIgnoreSSL` for test environments), and HTTP/SOCKS5 proxy with `HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY` support.
- Structured logging (`DEBUG`/`INFO`/`WARN`/`ERROR`), silent by default; opt in with `WithLogLevel` / `WithLogger`. Tokens are masked in logs and proxy credentials are never logged.
- Error types with `errors.Is` support: `APIError`, `ValidationError`, and error-code categories.

### Account APIs

- Get account list, balance and positions; position details (JP only).

### Activity APIs (US)

- Cash activities, transfer activities (summary and detail).

### Order APIs

- Preview, place, batch place (US only), replace and cancel orders; stock and option order operations.
- Query order detail, history and open orders.

### Instrument APIs

- Stock, crypto and futures instruments; futures products; event categories/series/events/markets.

### Market Data APIs

- Stock: historical bars, batch bars, snapshots, depth quotes, ticks, footprint and NOII (US only).
- Crypto: historical bars and snapshots.
- Futures: historical bars, snapshots, depth, ticks and footprint.
- Event contracts: snapshots, depth, ticks and historical bars.
- Options: historical bars, snapshots and ticks.
- Fundamentals, news, community, screener, analyst ratings and company profiles. Fundamentals methods require an explicit `category`. Cursor-paginated endpoints that return raw JSON expose their next cursor via `webull.NextPaginationKey`.

### Real-time data

- MQTT market data streaming: protobuf-decoded quotes, snapshots, ticks and event-contract data (`quote`, `snapshot`, `tick`, `event-quote`, `event-snapshot`, `event-tick`) plus JSON notices. The MQTT username/password are derived from the app key (callers supply only a session ID and an optional host). Reconnects automatically on a single supervisor goroutine, replays subscriptions, and reports unrecoverable failures through `WithMQTTOnError` (`ErrReconnectGaveUp`).
- gRPC trade events: order status streaming with automatic reconnection, HTTP/2 keepalive to detect half-open connections, and a reconnect counter that resets once a stream is healthy. `authError` / `subscribeExpired` and unrecoverable gRPC status codes are not retried.
- SSE trade events: a drop-in alternative to gRPC over an HTTP/2 event stream, with a read-timeout watchdog and the same reconnect semantics.
- Samples keep the API, trade-event (gRPC/SSE) and quotes (MQTT) hosts as separate settings (`optional_api_endpoint`, `optional_events_endpoint`, `optional_quotes_endpoint`), and MQTT streaming has its own runnable sample at `samples/data_streaming`.

### Watchlist APIs

- Create, update and delete watchlists; add, remove and update watchlist instruments. Write operations return `quotes.ErrNotApplied` when the server reports the change was not applied.

### Requirements

- Go 1.26 or later.
- github.com/eclipse/paho.mqtt.golang v1.5.1 (MQTT client)
- google.golang.org/grpc v1.83.1 (gRPC client)
- google.golang.org/protobuf v1.36.11 (Protobuf serialization)
- Transitive dependencies and their licenses are listed in `NOTICE` and `licenses/`.

---

## Version History

| Version | Description |
|---------|-------------|
| 1.0.1 | Add optional `AdjustType` to stock batch bars |
| 1.0.0 | Initial release |

---

## Version Management

Go SDK uses [Semantic Versioning](https://semver.org/) with the following version locations:

1. **`webull/version.go`** - Version constant in Go code
2. **Git tags** - Version tags for releases (e.g., `v1.0.0`)

When releasing a new version:
1. Update the `Version` constant in `webull/version.go`
2. Update this `CHANGELOG.md`
3. Create a git tag: `git tag v1.0.0`
4. Push the tag: `git push origin v1.0.0`

---

## Deprecation Policy

We follow semantic versioning and maintain backward compatibility within major versions.

- **Major versions (X.0.0)**: may contain breaking changes
- **Minor versions (1.X.0)**: new features, backward compatible
- **Patch versions (1.0.X)**: bug fixes, backward compatible

Deprecated features are announced in the changelog and removed in the next major release.

---

## Support

For questions or issues, please:
- Open a GitHub issue
- Contact the Webull OpenAPI support team
