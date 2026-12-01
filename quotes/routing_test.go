package quotes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// Market data HTTP requests go to the trading API host (ModuleAPI), like the
// Python and Java SDKs. ModuleQuotes is the MQTT broker only, so overriding it
// must not redirect HTTP queries.
func TestMarketDataHTTPUsesAPIHost(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":[]}`))
	}))
	defer srv.Close()

	c := webull.NewClient("key", "secret", webull.RegionUS,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleAPI, strings.TrimPrefix(srv.URL, "https://")),
		webull.WithEndpoint(webull.ModuleQuotes, "quotes.invalid"),
	)
	_, err := NewService(c).GetStockBatchBars(context.Background(), StockBatchBarsRequest{
		Symbols:  "AAPL",
		Category: webull.CategoryUSStock,
		Timespan: "M1",
		Count:    1,
	})
	if err != nil {
		t.Fatalf("GetStockBatchBars: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("API host hits = %d, want 1", hits.Load())
	}
}
