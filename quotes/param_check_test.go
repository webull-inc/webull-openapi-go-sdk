package quotes

import (
	"context"
	"net/http"
	"testing"
)

// AI-Assisted

func TestValidateDateRange(t *testing.T) {
	cases := []struct {
		name    string
		s, e    string
		max     int
		wantErr bool
	}{
		{"both empty", "", "", 365, false},
		{"only start", "2025-01-01", "", 365, false},
		{"same day", "2025-01-01", "2025-01-01", 365, false},
		{"365 days ok", "2025-01-01", "2026-01-01", 365, false},
		{"366 days rejected", "2025-01-01", "2026-01-02", 365, true},
		{"start after end", "2025-02-01", "2025-01-01", 0, true},
		{"no span limit", "2020-01-01", "2026-01-01", 0, false},
		{"bad format", "2025/01/01", "", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := validateDateRange(c.s, c.e, c.max); (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestMarketInsightLocalValidation(t *testing.T) {
	ctx := context.Background()
	called := false
	svc := newTestQuotesService(t, func(w http.ResponseWriter, r *http.Request) { called = true })
	if _, err := svc.GetEconomicCalendars(ctx, EconomicCalendarsRequest{StartDate: "2025-02-01", EndDate: "2025-01-01"}); err == nil {
		t.Error("economic calendar start>end should fail")
	}
	if _, err := svc.GetEconomicCalendars(ctx, EconomicCalendarsRequest{StartDate: "2025-01-01", EndDate: "2026-01-02"}); err == nil {
		t.Error("economic calendar >365 days should fail")
	}
	if _, err := svc.GetNewsSearch(ctx, NewsSearchRequest{Keyword: "AAPL", StartDate: "2025-02-01", EndDate: "2025-01-01"}); err == nil {
		t.Error("news search start>end should fail")
	}
	if _, err := svc.GetInstitutionHoldings(ctx, "  ", ""); err == nil {
		t.Error("blank cik should fail")
	}
	if _, err := svc.GetInstitutionHoldingChanges(ctx, "", "OPEN", 0, ""); err == nil {
		t.Error("empty cik should fail")
	}
	for _, c := range []int{-1, 31} {
		if _, err := svc.GetStockUnusualActivities(ctx, UnusualActivitiesRequest{Count: c}); err == nil {
			t.Errorf("count %d should fail", c)
		}
	}
	if called {
		t.Error("no request should be sent when validation fails")
	}
}
