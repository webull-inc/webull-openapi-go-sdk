package quotes

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// requireValidation asserts that call returns a ValidationError on the given field
// without any HTTP request reaching the server.
func requireValidation(t *testing.T, field string, call func(*Service) error) {
	t.Helper()
	svc := newTestQuotesService(t, func(http.ResponseWriter, *http.Request) {
		t.Errorf("request must not be sent (expected validation error on %s)", field)
	})
	var ve *webull.ValidationError
	if err := call(svc); !errors.As(err, &ve) || ve.Field != field {
		t.Fatalf("error = %v, want ValidationError on %q", err, field)
	}
}

func TestCryptoBars_Validation(t *testing.T) {
	ctx := context.Background()
	requireValidation(t, "symbols", func(s *Service) error {
		_, err := s.GetCryptoBars(ctx, CryptoBarsRequest{Category: webull.CategoryUSCrypto, Timespan: "d1"})
		return err
	})
	requireValidation(t, "category", func(s *Service) error {
		_, err := s.GetCryptoBars(ctx, CryptoBarsRequest{Symbols: "BTCUSD", Timespan: "d1"})
		return err
	})
	requireValidation(t, "timespan", func(s *Service) error {
		_, err := s.GetCryptoBars(ctx, CryptoBarsRequest{Symbols: "BTCUSD", Category: webull.CategoryUSCrypto})
		return err
	})
}

func TestCryptoBars_BuildsQuery(t *testing.T) {
	svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/market-data/crypto/bars/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("symbols") != "BTCUSD" || q.Get("category") != "US_CRYPTO" || q.Get("timespan") != "d1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		if q.Get("count") != "10" || q.Get("real_time_required") != "true" {
			t.Errorf("optional query = %s", r.URL.RawQuery)
		}
		respond(`[{"instrument_id":"1"}]`)(w, r)
	})
	bars, err := svc.GetCryptoBars(context.Background(), CryptoBarsRequest{
		Symbols: "BTCUSD", Category: webull.CategoryUSCrypto, Timespan: "d1", Count: 10, RealTimeRequired: true,
	})
	if err != nil {
		t.Fatalf("GetCryptoBars: %v", err)
	}
	if len(bars) != 1 {
		t.Errorf("bars = %d, want 1", len(bars))
	}
}

func TestAnalyst_Validation(t *testing.T) {
	ctx := context.Background()
	requireValidation(t, "symbol", func(s *Service) error {
		_, err := s.GetAnalystTargetPrice(ctx, "", webull.CategoryUSStock)
		return err
	})
	requireValidation(t, "category", func(s *Service) error {
		_, err := s.GetAnalystRating(ctx, "AAPL", "")
		return err
	})
}

func TestGetAnalystRating_Sends(t *testing.T) {
	svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/market-data/fundamentals/analysis/ratings/get" {
			t.Errorf("path = %s", r.URL.Path)
		}
		respond(`{"symbol":"AAPL","buy":"10"}`)(w, r)
	})
	rating, err := svc.GetAnalystRating(context.Background(), "AAPL", webull.CategoryUSStock)
	if err != nil {
		t.Fatalf("GetAnalystRating: %v", err)
	}
	if rating.Symbol != "AAPL" || rating.Buy != "10" {
		t.Errorf("rating = %+v", rating)
	}
}

func TestGetCompanyProfile_Validation(t *testing.T) {
	requireValidation(t, "symbol", func(s *Service) error {
		_, err := s.GetCompanyProfile(context.Background(), "", webull.CategoryUSStock)
		return err
	})
}

func TestCorpAction_Validation(t *testing.T) {
	// Region support is documented only (the SDK does not enforce it);
	// parameter validation still applies.
	svc := newTestQuotesServiceRegion(t, webull.RegionJP, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without instrument ids")
	})
	var ve *webull.ValidationError
	if _, err := svc.GetCorpAction(context.Background(), CorpActionRequest{EventTypes: "x"}); !errors.As(err, &ve) || ve.Field != "instrument_ids" {
		t.Fatalf("error = %v, want ValidationError on instrument_ids", err)
	}
}

func TestCorpAction_SendsPagination(t *testing.T) {
	svc := newTestQuotesServiceRegion(t, webull.RegionJP, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/instrument/corp-action" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("instrument_ids") != "1,2" || q.Get("event_types") != "301" || q.Get("page_number") != "2" || q.Get("page_size") != "50" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		respond(`[{"instrument_id":"1"}]`)(w, r)
	})
	actions, err := svc.GetCorpAction(context.Background(), CorpActionRequest{
		InstrumentIDs: "1,2", EventTypes: "301", PageNumber: 2, PageSize: 50,
	})
	if err != nil {
		t.Fatalf("GetCorpAction: %v", err)
	}
	if len(actions) != 1 {
		t.Errorf("actions = %d, want 1", len(actions))
	}
}

func TestWatchlistInstruments_Validation(t *testing.T) {
	ctx := context.Background()
	requireValidation(t, "watchlist_id", func(s *Service) error {
		_, err := s.GetWatchlistInstruments(ctx, "")
		return err
	})
	requireValidation(t, "watchlist_id", func(s *Service) error {
		return s.AddWatchlistInstruments(ctx, "", []WatchlistInstrumentParam{{}})
	})
}

func TestAddWatchlistInstruments_ResultHandling(t *testing.T) {
	ctx := context.Background()
	okSvc := newTestQuotesService(t, respond(`true`))
	if err := okSvc.AddWatchlistInstruments(ctx, "w1", []WatchlistInstrumentParam{{}}); err != nil {
		t.Errorf("true result: err = %v, want nil", err)
	}
	failSvc := newTestQuotesService(t, respond(`false`))
	if err := failSvc.AddWatchlistInstruments(ctx, "w1", []WatchlistInstrumentParam{{}}); !errors.Is(err, ErrNotApplied) {
		t.Errorf("false result: err = %v, want ErrNotApplied", err)
	}
}

func TestCreateWatchlist_Validation(t *testing.T) {
	requireValidation(t, "name", func(s *Service) error {
		_, err := s.CreateWatchlist(context.Background(), CreateWatchlistRequest{})
		return err
	})
}
