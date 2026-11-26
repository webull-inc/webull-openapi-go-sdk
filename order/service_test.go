package order

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// newTestService returns a Service whose API host is a local TLS test server.
func newTestService(t *testing.T, region webull.Region, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c := webull.NewClient("key", "secret", region,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleAPI, strings.TrimPrefix(srv.URL, "https://")),
	)
	return NewService(c)
}

func failOnRequest(t *testing.T) http.HandlerFunc {
	return func(http.ResponseWriter, *http.Request) {
		t.Error("request must not reach the server when validation fails")
	}
}

func TestPlaceOrder_Validation(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, failOnRequest(t))
	ctx := context.Background()

	tests := []struct {
		name  string
		req   *PlaceOrderRequest
		field string
	}{
		{"nil request", nil, "request"},
		{"missing account", &PlaceOrderRequest{NewOrders: []TradeOrderItem{{Symbol: "AAPL"}}}, "account_id"},
		{"missing orders", &PlaceOrderRequest{AccountID: "acct"}, "new_orders"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.PlaceOrder(ctx, tt.req)
			var ve *webull.ValidationError
			if !errors.As(err, &ve) || ve.Field != tt.field {
				t.Fatalf("error = %v, want ValidationError on %q", err, tt.field)
			}
		})
	}
}

func TestPlaceOrder_SendsRequest(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/trading/orders/place" {
			t.Errorf("request = %s %s, want POST /trading/orders/place", r.Method, r.URL.Path)
		}
		var body PlaceOrderRequest
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("body is not valid JSON: %v", err)
		}
		if body.AccountID != "acct" || len(body.NewOrders) != 1 || body.NewOrders[0].Symbol != "AAPL" {
			t.Errorf("body = %s, want account acct with one AAPL order", raw)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"client_order_id":"c1","order_id":"o1"}`))
	})

	resp, err := svc.PlaceOrder(context.Background(), &PlaceOrderRequest{
		AccountID: "acct",
		NewOrders: []TradeOrderItem{{ClientOrderID: "c1", Symbol: "AAPL", Side: "BUY", Quantity: "1"}},
	})
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if resp.OrderID != "o1" || resp.ClientOrderID != "c1" {
		t.Errorf("response = %+v, want order o1 / client c1", resp)
	}
}

func TestPlaceOrder_PropagatesAPIError(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error_code":"INVALID_QTY","message":"bad quantity"}`))
	})

	_, err := svc.PlaceOrder(context.Background(), &PlaceOrderRequest{
		AccountID: "acct",
		NewOrders: []TradeOrderItem{{Symbol: "AAPL"}},
	})
	var apiErr *webull.APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != "INVALID_QTY" {
		t.Fatalf("error = %v, want APIError INVALID_QTY", err)
	}
}

func TestCancelOrder_Validation(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, failOnRequest(t))
	ctx := context.Background()

	tests := []struct {
		name  string
		req   *CancelOrderRequest
		field string
	}{
		{"nil request", nil, "request"},
		{"missing account", &CancelOrderRequest{ClientOrderID: "c1"}, "account_id"},
		{"missing client order id", &CancelOrderRequest{AccountID: "acct"}, "client_order_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CancelOrder(ctx, tt.req)
			var ve *webull.ValidationError
			if !errors.As(err, &ve) || ve.Field != tt.field {
				t.Fatalf("error = %v, want ValidationError on %q", err, tt.field)
			}
		})
	}
}

func TestBatchPlaceOrder_Validation(t *testing.T) {
	// Region support is documented only (the SDK does not enforce it);
	// required-parameter validation still applies.
	svc := newTestService(t, webull.RegionHK, failOnRequest(t))
	_, err := svc.BatchPlaceOrder(context.Background(), &BatchPlaceOrderRequest{AccountID: "acct"})
	var ve *webull.ValidationError
	if !errors.As(err, &ve) || ve.Field != "batch_orders" {
		t.Fatalf("error = %v, want ValidationError on batch_orders", err)
	}
}

func TestNilRequests(t *testing.T) {
	svc := newTestService(t, webull.RegionUS, failOnRequest(t))
	ctx := context.Background()

	calls := map[string]func() error{
		"PlaceOrder":      func() error { _, err := svc.PlaceOrder(ctx, nil); return err },
		"ReplaceOrder":    func() error { _, err := svc.ReplaceOrder(ctx, nil); return err },
		"CancelOrder":     func() error { _, err := svc.CancelOrder(ctx, nil); return err },
		"PreviewOrder":    func() error { _, err := svc.PreviewOrder(ctx, nil); return err },
		"BatchPlaceOrder": func() error { _, err := svc.BatchPlaceOrder(ctx, nil); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var ve *webull.ValidationError
			if err := call(); !errors.As(err, &ve) || ve.Field != "request" {
				t.Fatalf("error = %v, want ValidationError on \"request\"", err)
			}
		})
	}
}
