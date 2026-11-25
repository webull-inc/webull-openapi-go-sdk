package quotes

import (
	"context"
	"net/http"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// okHandler records the request path and returns a minimal valid body so the
// query-building and happy paths are exercised.
func okHandler(t *testing.T, wantPath, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		respond(body)(w, r)
	}
}

func TestStockMarketData_HappyPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("GetStockSnapshots", func(t *testing.T) {
		svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) {
			if q := r.URL.Query(); q.Get("symbols") != "AAPL" || q.Get("category") != "US_STOCK" ||
				q.Get("extend_hour_required") != "true" || q.Has("overnight_required") {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			okHandler(t, "/market-data/stocks/snapshots/list", `[{"symbol":"AAPL"}]`)(w, r)
		})
		snaps, err := svc.GetStockSnapshots(ctx, StockSnapshotRequest{Symbols: "AAPL", Category: webull.CategoryUSStock, ExtendHourRequired: true})
		if err != nil || len(snaps) != 1 {
			t.Fatalf("snaps=%v err=%v", snaps, err)
		}
	})

	t.Run("GetStockQuotes", func(t *testing.T) {
		svc := newTestQuotesService(t, okHandler(t, "/market-data/stocks/depths/list", `{"symbol":"AAPL"}`))
		q, err := svc.GetStockQuotes(ctx, StockQuotesRequest{Symbol: "AAPL", Category: webull.CategoryUSStock})
		if err != nil || q.Symbol != "AAPL" {
			t.Fatalf("quote=%v err=%v", q, err)
		}
	})

	t.Run("GetStockTicks", func(t *testing.T) {
		svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) {
			if q := r.URL.Query(); q.Get("count") != "5" || q.Get("trading_sessions") != "CORE" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			okHandler(t, "/market-data/stocks/ticks/list", `{"symbol":"AAPL"}`)(w, r)
		})
		tk, err := svc.GetStockTicks(ctx, StockTickRequest{Symbol: "AAPL", Category: webull.CategoryUSStock, Count: 5, TradingSessions: "CORE"})
		if err != nil || tk.Symbol != "AAPL" {
			t.Fatalf("tick=%v err=%v", tk, err)
		}
	})
}

func TestStockMarketData_Validation(t *testing.T) {
	ctx := context.Background()
	requireValidation(t, "symbols", func(s *Service) error {
		_, e := s.GetStockSnapshots(ctx, StockSnapshotRequest{Category: webull.CategoryUSStock})
		return e
	})
	requireValidation(t, "category", func(s *Service) error {
		_, e := s.GetStockSnapshots(ctx, StockSnapshotRequest{Symbols: "AAPL"})
		return e
	})
	requireValidation(t, "symbol", func(s *Service) error {
		_, e := s.GetStockQuotes(ctx, StockQuotesRequest{Category: webull.CategoryUSStock})
		return e
	})
	requireValidation(t, "symbol", func(s *Service) error {
		_, e := s.GetStockTicks(ctx, StockTickRequest{Category: webull.CategoryUSStock})
		return e
	})
}

func TestOptionMarketData(t *testing.T) {
	ctx := context.Background()
	requireValidation(t, "symbols", func(s *Service) error {
		_, e := s.GetOptionBars(ctx, OptionBarsRequest{Category: webull.CategoryUSOption, Timespan: "m1"})
		return e
	})
	requireValidation(t, "timespan", func(s *Service) error {
		_, e := s.GetOptionBars(ctx, OptionBarsRequest{Symbols: "AAPL250117C00150000", Category: webull.CategoryUSOption})
		return e
	})

	svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("symbols") == "" || q.Get("timespan") != "m1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		okHandler(t, "/market-data/options/bars/list", `[{"instrument_id":"1"}]`)(w, r)
	})
	bars, err := svc.GetOptionBars(ctx, OptionBarsRequest{Symbols: "AAPL250117C00150000", Category: webull.CategoryUSOption, Timespan: "m1"})
	if err != nil || len(bars) != 1 {
		t.Fatalf("bars=%v err=%v", bars, err)
	}
}

func TestEventMarketData(t *testing.T) {
	ctx := context.Background()
	requireValidation(t, "symbols", func(s *Service) error { _, e := s.GetEventSnapshots(ctx, EventSnapshotRequest{}); return e })

	svc := newTestQuotesService(t, okHandler(t, "/market-data/event-contracts/snapshots/list", `[{"symbol":"X"}]`))
	snaps, err := svc.GetEventSnapshots(ctx, EventSnapshotRequest{Symbols: "X", Category: webull.CategoryUSEvent})
	if err != nil || len(snaps) != 1 {
		t.Fatalf("snaps=%v err=%v", snaps, err)
	}
}

func TestEodBar_ValidationOnly(t *testing.T) {
	// Region support is documented only (the SDK does not enforce it):
	// a JP-only note is on the method; requests go through.
	svc := newTestQuotesServiceRegion(t, webull.RegionUS, okHandler(t, "/market-data/eod-bars", `[]`))
	if _, err := svc.GetEodBar(context.Background(), EodBarRequest{InstrumentIDs: "1"}); err != nil {
		t.Fatalf("GetEodBar err = %v", err)
	}
}

func TestScreener_HappyPath(t *testing.T) {
	svc := newTestQuotesService(t, okHandler(t, "/market-data/screeners/gainers-losers/list", `[{"symbol":"AAPL"}]`))
	stocks, err := svc.ListGainersLosers(context.Background(), GainersLosersRequest{Category: webull.CategoryUSStock, Direction: "DESC"})
	if err != nil || len(stocks) != 1 {
		t.Fatalf("stocks=%v err=%v", stocks, err)
	}
}
