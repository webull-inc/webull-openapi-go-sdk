// Screener demo — rank lists (gainers/losers, most active, high dividend),
// market sentiment, sector rankings, and unusual-activity alerts.
//
// Run: go run ./samples/screener
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/webull-inc/webull-openapi-go-sdk/quotes"
	samplecfg "github.com/webull-inc/webull-openapi-go-sdk/samples/config"
	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ─── Configuration ──────────────────────────────────────────────────────────
// Values left as "<...>" placeholders fall back to the project-root .env
// (see .env.example); fill them in to run this sample standalone.
const (
	optionalAPIEndpoint    = "<api_endpoint>"    // used by Init (2FA token)
	optionalQuotesEndpoint = "<quotes_endpoint>" // market data host; reads optional_quotes_endpoint from .env
	yourAppKey             = "<your_app_key>"
	yourAppSecret          = "<your_app_secret>"
	regionID               = "<region_id>" // hk or us
)

func main() {
	c := samplecfg.NewClientWith(optionalAPIEndpoint, yourAppKey, yourAppSecret, regionID,
		samplecfg.WithQuotesEndpoint(optionalQuotesEndpoint))
	ctx := context.Background()
	if err := c.Init(ctx); err != nil {
		log.Fatalf("Init: %v", err)
	}

	svc := quotes.NewService(c)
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

	// Rank-type screeners.
	run("ListGainersLosers", func() (any, error) {
		return svc.ListGainersLosers(ctx, quotes.GainersLosersRequest{
			RankType:  "DAY_1",
			Category:  webull.CategoryUSStock,
			SortBy:    "CHANGE_RATIO",
			Direction: "DESC",
		})
	})
	run("ListMostActive", func() (any, error) {
		return svc.ListMostActive(ctx, quotes.MostActiveRequest{
			Category:  webull.CategoryUSStock,
			RankType:  "VOLUME",
			SortBy:    "VOLUME",
			Direction: "DESC",
		})
	})
	run("ListHighDividend", func() (any, error) {
		return svc.ListHighDividend(ctx, quotes.HighDividendRequest{
			Category:  webull.CategoryUSStock,
			SortBy:    "YIELD", // server enum: no DIVIDEND_YIELD; default YIELD
			Direction: "DESC",
		})
	})

	// Market sentiment.
	run("GetFearAndGreedIndex", func() (any, error) {
		return svc.GetFearAndGreedIndex(ctx, webull.CategoryUSStock)
	})

	// Sector rankings, then drill into one sector's stocks. The list response
	// carries no sector_id (verified against the gateway), so a fixed demo
	// value is used for the detail call.
	run("ListMarketSectors", func() (any, error) {
		return svc.ListMarketSectors(ctx, quotes.MarketSectorsRequest{
			Category:  webull.CategoryUSStock,
			AggType:   "MARKET_VALUE", // server enum: MARKET_VALUE / VOLUME
			Period:    "D1",           // server enum: D1 / D5 / MO1 / MO3
			Direction: "ASC",          // server default
		})
	})
	run("ListMarketSectorsDetail", func() (any, error) {
		return svc.ListMarketSectorsDetail(ctx, quotes.MarketSectorsDetailRequest{
			SectorID:  "6391", // demo sector
			Category:  webull.CategoryUSStock,
			Period:    "D1", // server enum: D1 / D5 / MO1 / MO3
			SortBy:    "CHANGE_RATIO",
			Direction: "ASC",
		})
	})

	// Unusual activity alerts.
	run("GetStockUnusualActivities", func() (any, error) {
		return svc.GetStockUnusualActivities(ctx, quotes.UnusualActivitiesRequest{
			Symbol:   "AAPL",
			Category: webull.CategoryUSStock,
			Count:    10,
		})
	})
}
