package instrument

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func newTestService(t *testing.T, region webull.Region, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c := webull.NewClient("key", "secret", region,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleQuotes, strings.TrimPrefix(srv.URL, "https://")),
	)
	return NewService(c)
}

func TestListStockInstruments_RequiresCategory(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without a category")
	})
	_, err := svc.ListStockInstruments(context.Background(), StockInstrumentsRequest{Symbols: "AAPL"})
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "category" {
		t.Fatalf("error = %v, want ValidationError on category", err)
	}
}

func TestListStockInstruments_QueryAndPagination(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trading/instruments/stocks/profiles/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("category") != "US_STOCK" || q.Get("symbols") != "AAPL,TSLA" || q.Get("pagination_key") != "cursor-1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"symbol":"AAPL"}],"pagination_key":"cursor-2"}`))
	})

	resp, err := svc.ListStockInstruments(context.Background(), StockInstrumentsRequest{
		Category:      webull.CategoryUSStock,
		Symbols:       "AAPL,TSLA",
		PaginationKey: "cursor-1",
	})
	if err != nil {
		t.Fatalf("ListStockInstruments: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Symbol != "AAPL" {
		t.Errorf("data = %+v", resp.Data)
	}
	if !resp.HasNext() || resp.PaginationKey != "cursor-2" {
		t.Errorf("pagination = %q, HasNext=%v", resp.PaginationKey, resp.HasNext())
	}
}

func TestGetFuturesInstruments_RequiresCategory(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without a category")
	})
	_, err := svc.GetFuturesInstruments(context.Background(), FuturesInstrumentsRequest{Symbols: "ES"})
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "category" {
		t.Fatalf("error = %v, want ValidationError on category", err)
	}
}

func TestGetFuturesProductClasses_RequiresCategory(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without a category")
	})
	_, err := svc.GetFuturesProductClasses(context.Background(), "")
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "category" {
		t.Fatalf("error = %v, want ValidationError on category", err)
	}
}

func TestGetTradeInstrumentDetail_Validation(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without an instrument id")
	})
	_, err := svc.GetTradeInstrumentDetail(context.Background(), "")
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "instrument_id" {
		t.Fatalf("error = %v, want ValidationError on instrument_id", err)
	}
}

func TestGetFuturesInstruments_PropagatesAPIError(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error_code":"BAD","message":"bad"}`))
	})
	_, err := svc.GetFuturesInstruments(context.Background(), FuturesInstrumentsRequest{Category: webull.CategoryUSFutures})
	var apiErr *webull.APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != "BAD" {
		t.Fatalf("error = %v, want APIError BAD", err)
	}
}

func TestListCryptoInstruments_BuildsQuery(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trading/instruments/crypto/profiles/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("category") != "US_CRYPTO" || q.Get("symbols") != "BTCUSD" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"symbol":"BTCUSD"}]}`))
	})
	resp, err := svc.ListCryptoInstruments(context.Background(), CryptoInstrumentsRequest{
		Category: webull.CategoryUSCrypto, Symbols: "BTCUSD",
	})
	if err != nil {
		t.Fatalf("ListCryptoInstruments: %v", err)
	}
	if len(resp.Data) != 1 || resp.HasNext() {
		t.Errorf("resp = %+v HasNext=%v", resp.Data, resp.HasNext())
	}
}

func TestGetFuturesProducts_RequiresCategory(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without a category")
	})
	_, err := svc.GetFuturesProducts(context.Background(), FuturesProductsRequest{})
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "category" {
		t.Fatalf("error = %v, want ValidationError on category", err)
	}
}

func TestGetFuturesProducts_SendsQuery(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trading/instruments/futures/product-codes/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if q := r.URL.Query(); q.Get("category") != "US_FUTURES" || q.Get("product_class_id") != "7" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"product_class_id":7}]`))
	})
	products, err := svc.GetFuturesProducts(context.Background(), FuturesProductsRequest{
		Category: webull.CategoryUSFutures, ProductClassID: "7",
	})
	if err != nil {
		t.Fatalf("GetFuturesProducts: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("products = %d, want 1", len(products))
	}
}

func TestGetEventCategories(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trading/instruments/event-contracts/categories/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"category_code":"POLITICS"}]`))
	})
	cats, err := svc.GetEventCategories(context.Background())
	if err != nil {
		t.Fatalf("GetEventCategories: %v", err)
	}
	if len(cats) != 1 || cats[0].CategoryCode != "POLITICS" {
		t.Errorf("cats = %+v", cats)
	}
}
