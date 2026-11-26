// Order demo — preview / place / batch / replace / cancel a limit order,
// plus open orders, history, executions, and the trade calendar.
//
// WARNING: Place/Batch/Replace submit real orders; review before running
// against a live account.
//
// Run: go run ./samples/order
package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/webull-inc/webull-openapi-go-sdk/order"
	samplecfg "github.com/webull-inc/webull-openapi-go-sdk/samples/config"
)

// ─── Configuration ──────────────────────────────────────────────────────────
// Values left as "<...>" placeholders fall back to the project-root .env
// (see .env.example); fill them in to run this sample standalone.
const (
	optionalAPIEndpoint = "<api_endpoint>"
	yourAppKey          = "<your_app_key>"
	yourAppSecret       = "<your_app_secret>"
	regionID            = "<region_id>" // hk or us
	accountID           = "<your_account_id>"
)

func main() {
	c := samplecfg.NewClientWith(optionalAPIEndpoint, yourAppKey, yourAppSecret, regionID)
	ctx := context.Background()
	if err := c.Init(ctx); err != nil {
		log.Fatalf("Init: %v", err)
	}

	acctID := samplecfg.AccountIDWith(accountID)
	svc := order.NewService(c)
	run := func(name string, fn func() (any, error)) {
		fmt.Printf("=== %s ===\n", name)
		v, err := fn()
		if err != nil {
			fmt.Printf("%s error: %v\n\n", name, err)
			return
		}
		if v == nil {
			fmt.Printf("%s success\n\n", name)
			return
		}
		samplecfg.Dump(name, v)
		fmt.Println()
	}

	// Order queries first — they return data for any account.
	run("ListOpenOrders", func() (any, error) {
		return svc.ListOpenOrders(ctx, order.OpenOrdersRequest{AccountID: acctID})
	})
	run("ListOrderHistory", func() (any, error) {
		return svc.ListOrderHistory(ctx, order.OrderHistoryRequest{AccountID: acctID})
	})
	if c.Region() == "hk" { // executions are HK-only
		run("ListOrderExecutions", func() (any, error) {
			return svc.ListOrderExecutions(ctx, order.OrderExecutionsRequest{AccountID: acctID})
		})
	}
	run("GetTradeCalendar", func() (any, error) {
		return svc.GetTradeCalendar(ctx, order.TradeCalendarRequest{
			Market: "US",
			Start:  "2026-01-01",
			End:    "2026-01-30", // max 30 days per request
		})
	})

	// Place a single small limit order (a long way below market to avoid
	// accidental fills), then query, replace, and cancel it.
	clientOrderID := fmt.Sprintf("go-sdk-%d", time.Now().UnixNano())
	newOrders := []order.TradeOrderItem{
		{
			ClientOrderID:         clientOrderID,
			ComboType:             "NORMAL",
			Symbol:                "BULL",
			Market:                "US",
			InstrumentType:        "EQUITY",
			Side:                  "BUY",
			OrderType:             "LIMIT",
			TimeInForce:           "DAY",
			EntrustType:           "QTY",
			SupportTradingSession: "CORE",
			Quantity:              "1",
			LimitPrice:            "1.00",
		},
	}

	run("PreviewOrder", func() (any, error) {
		return svc.PreviewOrder(ctx, &order.PreviewOrderRequest{
			AccountID: acctID,
			NewOrders: newOrders,
		})
	})

	run("PlaceOrder", func() (any, error) {
		return svc.PlaceOrder(ctx, &order.PlaceOrderRequest{
			AccountID: acctID,
			NewOrders: newOrders,
		})
	})

	run("GetOrderDetail", func() (any, error) {
		return svc.GetOrderDetail(ctx, acctID, clientOrderID)
	})

	// The order may sit in PENDING_SUBMIT right after placement; server
	// rejects replaces until it lands (417). Poll GetOrderDetail briefly.
	for i := 0; i < 10; i++ {
		detail, err := svc.GetOrderDetail(ctx, acctID, clientOrderID)
		if err != nil {
			break
		}
		var status string
		if len(detail.Orders) > 0 {
			status = detail.Orders[0].Status
		}
		if !strings.Contains(status, "PENDING_SUBMIT") {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	run("ReplaceOrder", func() (any, error) {
		resp, err := svc.ReplaceOrder(ctx, &order.ReplaceOrderRequest{
			AccountID: acctID,
			ModifyOrders: []order.TradeOrderItem{
				{ClientOrderID: clientOrderID, Quantity: "1", LimitPrice: "0.90"},
			},
		})
		if err != nil && strings.Contains(err.Error(), "PENDING_SUBMIT") {
			// Still submitting — treat as a transient skip.
			return "order still submitting, replace skipped", nil
		}
		return resp, err
	})

	// Wait for an in-flight replace to settle before cancelling, and retry
	// briefly on the transient "ongoing modification" rejection.
	run("CancelOrder", func() (any, error) {
		for i := 0; i < 6; i++ {
			resp, err := svc.CancelOrder(ctx, &order.CancelOrderRequest{
				AccountID:     acctID,
				ClientOrderID: clientOrderID,
			})
			if err == nil || !strings.Contains(err.Error(), "PENDING_REPLACE") {
				return resp, err
			}
			time.Sleep(time.Second)
		}
		return "cancel kept hitting an in-flight replace", nil
	})

	// Cancel leftover open orders (e.g. from aborted runs) so the batch
	// below does not collide with open BULL orders.
	if page, err := svc.ListOpenOrders(ctx, order.OpenOrdersRequest{AccountID: acctID}); err == nil {
		for _, o := range page.Data {
			if o.ClientOrderID == "" {
				continue
			}
			_, err := svc.CancelOrder(ctx, &order.CancelOrderRequest{AccountID: acctID, ClientOrderID: o.ClientOrderID})
			if err != nil {
				fmt.Printf("cancel leftover %s: %v\n", o.ClientOrderID, err)
			}
		}
		time.Sleep(2 * time.Second) // cancellations settle asynchronously
	}

	// Batch placement: two orders for two different symbols (same-symbol
	// pairs are rejected with BATCH_ORDER_ERR_SAME_SYMBOL_HAS_BOX).
	now := time.Now().UnixNano()
	run("BatchPlaceOrder", func() (any, error) {
		return svc.BatchPlaceOrder(ctx, &order.BatchPlaceOrderRequest{
			AccountID: acctID,
			BatchOrders: []order.TradeOrderItem{
				{
					ClientOrderID:         fmt.Sprintf("go-sdk-batch-%d-1", now),
					ComboType:             "NORMAL",
					Symbol:                "BULL",
					Market:                "US",
					InstrumentType:        "EQUITY",
					Side:                  "BUY",
					OrderType:             "LIMIT",
					TimeInForce:           "DAY",
					EntrustType:           "QTY",
					SupportTradingSession: "CORE",
					Quantity:              "1",
					LimitPrice:            "1.00",
				},
				{
					ClientOrderID:         fmt.Sprintf("go-sdk-batch-%d-2", now),
					ComboType:             "NORMAL",
					Symbol:                "TSLA",
					Market:                "US",
					InstrumentType:        "EQUITY",
					Side:                  "SELL",
					OrderType:             "LIMIT",
					TimeInForce:           "DAY",
					EntrustType:           "QTY",
					SupportTradingSession: "CORE",
					Quantity:              "1",
					LimitPrice:            "999.00",
				},
			},
		})
	})

	// Final hygiene: cancel any remaining open orders created by this run.
	time.Sleep(2 * time.Second)
	if page, err := svc.ListOpenOrders(ctx, order.OpenOrdersRequest{AccountID: acctID}); err == nil {
		for _, o := range page.Data {
			if o.ClientOrderID == "" {
				continue
			}
			_, _ = svc.CancelOrder(ctx, &order.CancelOrderRequest{AccountID: acctID, ClientOrderID: o.ClientOrderID})
		}
	}
}
