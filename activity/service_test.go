package activity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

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

func TestListCashActivities_HappyPathAnyRegion(t *testing.T) {
	// Region support is documented only (the SDK does not enforce it):
	// a US-only note sits on the method; requests go through.
	svc := newSvc(t, webull.RegionHK, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[],"pagination_key":""}`))
	}))
	if _, err := svc.ListCashActivities(context.Background(), CashActivitiesRequest{AccountID: "acct"}); err != nil {
		t.Fatalf("ListCashActivities err = %v", err)
	}
}

func TestListCashActivities_RequiresAccountID(t *testing.T) {
	svc := newSvc(t, webull.RegionUS, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent without an account id")
	})
	var ve *webull.ValidationError
	if _, err := svc.ListCashActivities(context.Background(), CashActivitiesRequest{}); !errors.As(err, &ve) || ve.Field != "account_id" {
		t.Fatalf("error = %v, want ValidationError on account_id", err)
	}
}

func TestListCashActivities_QueryAndPagination(t *testing.T) {
	svc := newSvc(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trading/activities/cash-activities/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("account_id") != "acct" || q.Get("activity_types") != "DEPOSIT" || q.Get("pagination_key") != "c1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{}],"pagination_key":"c2"}`))
	})
	resp, err := svc.ListCashActivities(context.Background(), CashActivitiesRequest{
		AccountID: "acct", ActivityTypes: "DEPOSIT", PaginationKey: "c1",
	})
	if err != nil || len(resp.Data) != 1 || resp.PaginationKey != "c2" {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
}

func TestTransferActivities_HappyPathAnyRegion(t *testing.T) {
	// Region support is documented only (the SDK does not enforce it):
	// a US-only note sits on the method; requests go through.
	svc := newSvc(t, webull.RegionJP, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	if _, err := svc.ListTransferActivities(context.Background(), TransferActivitiesRequest{AccountID: "acct"}); err != nil {
		t.Fatalf("ListTransferActivities err = %v", err)
	}
	if _, err := svc.GetTransferActivityDetail(context.Background(), "acct", "t1"); err != nil {
		t.Fatalf("GetTransferActivityDetail err = %v", err)
	}
}
