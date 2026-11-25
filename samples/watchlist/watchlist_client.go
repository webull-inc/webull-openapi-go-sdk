// Watchlist demo — create / rename / delete a watchlist and add, list,
// update, and remove its instruments with cleanup.
//
// Run: go run ./samples/watchlist
package main

import (
	"context"
	"fmt"
	"log"
	"time"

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

	// List existing watchlists.
	run("GetWatchlists", func() (any, error) {
		return svc.GetWatchlists(ctx)
	})

	// Create a temporary watchlist that is cleaned up at the end.
	sort := 1
	var watchlistID string
	run("CreateWatchlist", func() (any, error) {
		resp, err := svc.CreateWatchlist(ctx, quotes.CreateWatchlistRequest{
			Name: fmt.Sprintf("GoSDK-%d", time.Now().Unix()),
			Sort: &sort,
		})
		if err == nil {
			watchlistID = resp.WatchlistID
		}
		return resp, err
	})
	if watchlistID == "" {
		log.Fatal("CreateWatchlist failed, cannot continue.")
	}
	defer func() {
		if err := svc.DeleteWatchlist(ctx, watchlistID); err != nil {
			fmt.Printf("DeleteWatchlist cleanup error: %v\n", err)
		} else {
			fmt.Println("\n=== DeleteWatchlist === cleanup done")
		}
	}()

	// Watchlist instruments CRUD.
	run("AddWatchlistInstruments", func() (any, error) {
		err := svc.AddWatchlistInstruments(ctx, watchlistID, []quotes.WatchlistInstrumentParam{
			{Symbol: "AAPL", Category: webull.CategoryUSStock},
			{Symbol: "MSFT", Category: webull.CategoryUSStock},
		})
		if err != nil {
			return nil, err
		}
		return svc.GetWatchlistInstruments(ctx, watchlistID)
	})

	sort1, sort2 := 1, 2
	run("UpdateWatchlistInstruments", func() (any, error) {
		return nil, svc.UpdateWatchlistInstruments(ctx, watchlistID, []quotes.WatchlistInstrumentParam{
			{Symbol: "AAPL", Category: webull.CategoryUSStock, Sort: &sort1},
			{Symbol: "GOOGL", Category: webull.CategoryUSStock, Sort: &sort2},
		})
	})

	run("RemoveWatchlistInstruments", func() (any, error) {
		return nil, svc.RemoveWatchlistInstruments(ctx, watchlistID, []quotes.WatchlistInstrumentParam{
			{Symbol: "GOOGL", Category: webull.CategoryUSStock},
		})
	})

	// Rename the watchlist.
	run("UpdateWatchlist", func() (any, error) {
		return nil, svc.UpdateWatchlist(ctx, quotes.UpdateWatchlistRequest{
			WatchlistID: watchlistID,
			Name:        "GoSDK-Demo-Updated",
		})
	})
}
