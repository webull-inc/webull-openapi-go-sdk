package account

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func TestGetAccountList(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/trading/accounts/list" {
			t.Errorf("request = %s %s, want GET /trading/accounts/list", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"account_id":"a1","account_type":"CASH"},{"account_id":"a2"}]`))
	}))
	defer srv.Close()

	c := webull.NewClient("key", "secret", webull.RegionUS,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleAPI, strings.TrimPrefix(srv.URL, "https://")),
	)
	accounts, err := NewService(c).GetAccountList(context.Background())
	if err != nil {
		t.Fatalf("GetAccountList: %v", err)
	}
	if len(accounts) != 2 || accounts[0].AccountID != "a1" || accounts[0].AccountType != "CASH" {
		t.Errorf("accounts = %+v, want a1 (CASH) and a2", accounts)
	}
}

func newSvc(t *testing.T, region webull.Region, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c := webull.NewClient("key", "secret", region,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleAPI, strings.TrimPrefix(srv.URL, "https://")),
	)
	return NewService(c)
}

func TestGetBalance(t *testing.T) {
	svc := newSvc(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trading/assets/balances/get" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if q := r.URL.Query(); q.Get("account_id") != "acct" || q.Get("total_asset_currency") != "USD" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total_asset_currency":"USD","total_cash_balance":"100"}`))
	})
	bal, err := svc.GetBalance(context.Background(), "acct", "USD")
	if err != nil || bal.TotalAssetCurrency != "USD" || bal.TotalCashBalance != "100" {
		t.Fatalf("bal=%+v err=%v", bal, err)
	}
}

func TestGetBalance_RequiresAccountID(t *testing.T) {
	svc := newSvc(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without an account id")
	})
	_, err := svc.GetBalance(context.Background(), "")
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "account_id" {
		t.Fatalf("error = %v, want ValidationError on account_id", err)
	}
}

func TestGetPositions(t *testing.T) {
	svc := newSvc(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("account_id") != "acct" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"symbol":"AAPL"}]`))
	})
	pos, err := svc.GetPositions(context.Background(), "acct")
	if err != nil || len(pos) != 1 || pos[0].Symbol != "AAPL" {
		t.Fatalf("pos=%v err=%v", pos, err)
	}
}

func TestListPositionDetails_HappyPath(t *testing.T) {
	// Region support is documented only (the SDK does not enforce it):
	// a JP-only note sits on the method; requests go through.
	svc := newSvc(t, webull.RegionUS, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	if _, err := svc.ListPositionDetails(context.Background(), PositionDetailsRequest{AccountID: "acct", InstrumentID: "inst"}); err != nil {
		t.Fatalf("ListPositionDetails err = %v", err)
	}
}
