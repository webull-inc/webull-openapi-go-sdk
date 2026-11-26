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

func newTestQuotesService(t *testing.T, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c := webull.NewClient("key", "secret", webull.RegionUS,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleQuotes, strings.TrimPrefix(srv.URL, "https://")),
	)
	return NewService(c)
}

func respond(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

func TestWatchlistWrites_ResultHandling(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{"true is success", "true", false},
		{"false is not applied", "false", true},
		{"empty body is success", "", false},
		{"null is success", "null", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestQuotesService(t, respond(tt.body))
			ctx := context.Background()
			calls := map[string]func() error{
				"UpdateWatchlist": func() error {
					return svc.UpdateWatchlist(ctx, UpdateWatchlistRequest{WatchlistID: "w1", Name: "n"})
				},
				"DeleteWatchlist": func() error { return svc.DeleteWatchlist(ctx, "w1") },
			}
			for name, call := range calls {
				err := call()
				if tt.wantErr {
					if !errors.Is(err, ErrNotApplied) {
						t.Errorf("%s: error = %v, want ErrNotApplied", name, err)
					}
				} else if err != nil {
					t.Errorf("%s: error = %v, want nil", name, err)
				}
			}
		})
	}
}

func TestFundamentals_RequireCategory(t *testing.T) {
	svc := newTestQuotesService(t, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without a category")
	})
	ctx := context.Background()

	calls := map[string]func() error{
		"GetCapitalFlow":      func() error { _, err := svc.GetCapitalFlow(ctx, "AAPL", "", 5); return err },
		"GetEarningsCalendar": func() error { _, err := svc.GetEarningsCalendar(ctx, "AAPL", ""); return err },
		"GetFinancialsIncome": func() error { _, err := svc.GetFinancialsIncome(ctx, "AAPL", "", "Q", 4); return err },
		"ListFundDividends":   func() error { _, err := svc.ListFundDividends(ctx, "QQQ", "", ""); return err },
	}
	for name, call := range calls {
		var ve *webull.ValidationError
		if err := call(); !errors.As(err, &ve) || ve.Field != "category" {
			t.Errorf("%s: error = %v, want ValidationError on category", name, err)
		}
	}
}

func TestFundamentals_SendsCategory(t *testing.T) {
	svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("category"); got != "HK_STOCK" {
			t.Errorf("category = %q, want HK_STOCK", got)
		}
		respond(`{}`)(w, r)
	})
	if _, err := svc.GetCapitalFlow(context.Background(), "00700", webull.CategoryHKStock, 5); err != nil {
		t.Fatalf("GetCapitalFlow: %v", err)
	}
}

func newTestQuotesServiceRegion(t *testing.T, region webull.Region, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c := webull.NewClient("key", "secret", region,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleQuotes, strings.TrimPrefix(srv.URL, "https://")),
	)
	return NewService(c)
}
