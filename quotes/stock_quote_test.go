package quotes

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func TestGetStockSnapshots_Validation(t *testing.T) {
	svc := NewService(webull.NewClient("key", "secret", webull.RegionUS))
	ctx := context.Background()

	tests := []struct {
		name  string
		req   StockSnapshotRequest
		field string
	}{
		{"missing symbols", StockSnapshotRequest{Category: webull.CategoryUSStock}, "symbols"},
		{"missing category", StockSnapshotRequest{Symbols: "AAPL"}, "category"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.GetStockSnapshots(ctx, tt.req)
			var ve *webull.ValidationError
			if !errors.As(err, &ve) || ve.Field != tt.field {
				t.Fatalf("error = %v, want ValidationError on %q", err, tt.field)
			}
		})
	}
}

func TestGetStockSnapshots_BuildsQuery(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/market-data/stocks/snapshots/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		want := map[string]string{
			"symbols":              "AAPL,TSLA",
			"category":             "US_STOCK",
			"extend_hour_required": "true",
		}
		for k, v := range want {
			if got := q.Get(k); got != v {
				t.Errorf("query %s = %q, want %q", k, got, v)
			}
		}
		if q.Has("overnight_required") {
			t.Error("overnight_required must be omitted when false")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"symbol":"AAPL"}]`))
	}))
	defer srv.Close()

	c := webull.NewClient("key", "secret", webull.RegionUS,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleQuotes, strings.TrimPrefix(srv.URL, "https://")),
	)
	snaps, err := NewService(c).GetStockSnapshots(context.Background(), StockSnapshotRequest{
		Symbols:            "AAPL,TSLA",
		Category:           webull.CategoryUSStock,
		ExtendHourRequired: true,
	})
	if err != nil {
		t.Fatalf("GetStockSnapshots: %v", err)
	}
	if len(snaps) != 1 {
		t.Errorf("snapshots = %d, want 1", len(snaps))
	}
}
