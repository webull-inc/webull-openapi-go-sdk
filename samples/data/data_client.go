// Market data demo — instrument profiles and all market-data endpoints:
// stock / crypto / futures / option / event-contract quotes, fundamentals,
// news, community, and fund data. US-only sections are skipped for other
// regions automatically.
//
// Run: go run ./samples/data
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/webull-inc/webull-openapi-go-sdk/instrument"
	"github.com/webull-inc/webull-openapi-go-sdk/quotes"
	samplecfg "github.com/webull-inc/webull-openapi-go-sdk/samples/config"
	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ─── Configuration ──────────────────────────────────────────────────────────
// Values left as "<...>" placeholders fall back to the project-root .env
// (see .env.example); fill them in to run this sample standalone.
const (
	usStock        = "AAPL"
	usEventSymbol  = "KXCPIYOY-26NOV-T3.9" // event contract
	usOptionSymbol = "AAPL261120P00330000" // option contract (OSI format, no spaces)
)

// Per-sample credentials. Replace the placeholders to run
// this sample standalone, or leave them to read the values from .env.
const (
	optionalAPIEndpoint    = "<api_endpoint>"    // used by Init (2FA token) and GetTradeInstrumentDetail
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

	quotesSvc := quotes.NewService(c)
	instrSvc := instrument.NewService(c)
	region := c.Region()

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

	// ------------------------------------------------------------------
	// 1. Instruments
	// ------------------------------------------------------------------
	stockCategory, stockSymbols := webull.CategoryUSStock, "AAPL,TSLA"
	var instrumentID string
	run("ListStockInstruments", func() (any, error) {
		resp, err := instrSvc.ListStockInstruments(ctx, instrument.StockInstrumentsRequest{
			Category: stockCategory,
			Symbols:  stockSymbols,
		})
		if err == nil && len(resp.Data) > 0 {
			instrumentID = resp.Data[0].InstrumentID
		}
		return resp, err
	})

	// Detail by instrument ID (ID comes from the list above).
	run("GetTradeInstrumentDetail", func() (any, error) {
		if instrumentID == "" {
			return "no instrument_id available, skipped", nil
		}
		return instrSvc.GetTradeInstrumentDetail(ctx, instrumentID)
	})

	if region == webull.RegionUS {
		run("GetFuturesInstruments", func() (any, error) {
			return instrSvc.GetFuturesInstruments(ctx, instrument.FuturesInstrumentsRequest{
				Category: webull.CategoryUSFutures,
				Symbols:  "ESM6",
			})
		})
		run("ListCryptoInstruments", func() (any, error) {
			return instrSvc.ListCryptoInstruments(ctx, instrument.CryptoInstrumentsRequest{
				Category: webull.CategoryUSCrypto,
				Symbols:  "BTCUSD",
			})
		})
		run("GetFuturesProductClasses", func() (any, error) {
			return instrSvc.GetFuturesProductClasses(ctx, webull.CategoryUSFutures)
		})
		run("GetFuturesProducts", func() (any, error) {
			return instrSvc.GetFuturesProducts(ctx, instrument.FuturesProductsRequest{
				Category: webull.CategoryUSFutures,
			})
		})
		run("ListOptionContracts", func() (any, error) {
			return instrSvc.ListOptionContracts(ctx, instrument.OptionContractsRequest{
				Category:          webull.CategoryUSOption,
				UnderlyingSymbols: usStock,
			})
		})

		// Event contracts: categories -> series -> events / instruments.
		var eventCategory string
		run("GetEventCategories", func() (any, error) {
			cats, err := instrSvc.GetEventCategories(ctx)
			if err == nil && len(cats) > 0 {
				eventCategory = cats[0].CategoryCode
			}
			return cats, err
		})
		var seriesSymbol string
		run("ListEventSeries", func() (any, error) {
			resp, err := instrSvc.ListEventSeries(ctx, instrument.EventSeriesRequest{
				Category: webull.Category(eventCategory),
			})
			if err == nil && len(resp.Data) > 0 {
				seriesSymbol = resp.Data[0].Symbol
			}
			return resp, err
		})
		if seriesSymbol != "" {
			run("GetEventEvents", func() (any, error) {
				return instrSvc.GetEventEvents(ctx, instrument.EventEventsRequest{
					SeriesSymbol: seriesSymbol,
				})
			})
			run("ListEventInstruments", func() (any, error) {
				return instrSvc.ListEventInstruments(ctx, instrument.EventMarketsRequest{
					SeriesSymbol: seriesSymbol,
				})
			})
		}
	} else {
		fmt.Printf("(skipping futures/crypto/option/event instruments — US only, region=%s)\n\n", region)
	}

	// ------------------------------------------------------------------
	// 2. Stock quotes
	// ------------------------------------------------------------------
	run("GetStockBatchBars", func() (any, error) {
		return quotesSvc.GetStockBatchBars(ctx, quotes.StockBatchBarsRequest{
			Symbols:  stockSymbols,
			Category: stockCategory,
			Timespan: "D",
			Count:    3,
		})
	})
	run("GetStockSnapshots", func() (any, error) {
		return quotesSvc.GetStockSnapshots(ctx, quotes.StockSnapshotRequest{
			Symbols:  usStock,
			Category: webull.CategoryUSStock,
		})
	})
	run("GetStockQuotes", func() (any, error) {
		return quotesSvc.GetStockQuotes(ctx, quotes.StockQuotesRequest{
			Symbol:   usStock,
			Category: webull.CategoryUSStock,
			Depth:    1, // L2 depth requires a market-data subscription; 1 always works
		})
	})
	run("GetStockTicks", func() (any, error) {
		return quotesSvc.GetStockTicks(ctx, quotes.StockTickRequest{
			Symbol:   usStock,
			Category: webull.CategoryUSStock,
			Count:    10,
		})
	})
	run("GetStockFootprint", func() (any, error) {
		return quotesSvc.GetStockFootprint(ctx, quotes.StockFootprintRequest{
			Symbols:  usStock,
			Category: webull.CategoryUSStock,
			Timespan: "M5",
			Count:    3,
		})
	})
	if region == webull.RegionUS {
		run("GetStockNoiiBars", func() (any, error) {
			return quotesSvc.GetStockNoiiBars(ctx, quotes.StockNoiiBarsRequest{
				Symbol:              usStock,
				Category:            webull.CategoryUSStock,
				ImbalanceActionType: "PRE_OPEN",
			})
		})
	}

	// EOD bars and corporate actions (JP region only, by instrument ID).
	if region == webull.RegionJP {
		run("GetEodBar", func() (any, error) {
			if instrumentID == "" {
				return "no instrument_id available, skipped", nil
			}
			return quotesSvc.GetEodBar(ctx, quotes.EodBarRequest{
				InstrumentIDs: instrumentID,
				Count:         5,
			})
		})
		run("GetCorpAction", func() (any, error) {
			if instrumentID == "" {
				return "no instrument_id available, skipped", nil
			}
			return quotesSvc.GetCorpAction(ctx, quotes.CorpActionRequest{
				InstrumentIDs: instrumentID,
			})
		})
	}

	// ------------------------------------------------------------------
	// 3. Crypto quotes (US only)
	// ------------------------------------------------------------------
	if region == webull.RegionUS {
		run("GetCryptoBars", func() (any, error) {
			return quotesSvc.GetCryptoBars(ctx, quotes.CryptoBarsRequest{
				Symbols:  "BTCUSD",
				Category: webull.CategoryUSCrypto,
				Timespan: "D",
				Count:    5,
			})
		})
		run("GetCryptoSnapshots", func() (any, error) {
			return quotesSvc.GetCryptoSnapshots(ctx, quotes.CryptoSnapshotRequest{
				Symbols:  "BTCUSD",
				Category: webull.CategoryUSCrypto,
			})
		})

		// ------------------------------------------------------------------
		// 4. Futures quotes (US only)
		// ------------------------------------------------------------------
		run("GetFuturesBars", func() (any, error) {
			return quotesSvc.GetFuturesBars(ctx, quotes.FuturesBarsRequest{
				Symbols:  "ESM6",
				Category: webull.CategoryUSFutures,
				Timespan: "D",
				Count:    5,
			})
		})
		run("GetFuturesSnapshots", func() (any, error) {
			return quotesSvc.GetFuturesSnapshots(ctx, quotes.FuturesSnapshotRequest{
				Symbols:  "ESM6",
				Category: webull.CategoryUSFutures,
			})
		})
		run("GetFuturesDepth", func() (any, error) {
			return quotesSvc.GetFuturesDepth(ctx, quotes.FuturesDepthRequest{
				Symbol:   "ESM6",
				Category: webull.CategoryUSFutures,
				Depth:    1, // deeper L2 requires a market-data subscription
			})
		})

		// ------------------------------------------------------------------
		// 5. Option quotes (US only)
		// ------------------------------------------------------------------
		run("GetOptionBars", func() (any, error) {
			return quotesSvc.GetOptionBars(ctx, quotes.OptionBarsRequest{
				Symbols:  usOptionSymbol,
				Category: webull.CategoryUSOption,
				Timespan: "D",
				Count:    10,
			})
		})
		run("GetOptionSnapshots", func() (any, error) {
			return quotesSvc.GetOptionSnapshots(ctx, quotes.OptionSnapshotRequest{
				Symbols:  usOptionSymbol,
				Category: webull.CategoryUSOption,
			})
		})
		run("GetOptionTicks", func() (any, error) {
			return quotesSvc.GetOptionTicks(ctx, quotes.OptionTickRequest{
				Symbol:   usOptionSymbol,
				Category: webull.CategoryUSOption,
				Count:    10,
			})
		})

		// ------------------------------------------------------------------
		// 6. Event-contract quotes (US only)
		// ------------------------------------------------------------------
		run("GetEventSnapshots", func() (any, error) {
			return quotesSvc.GetEventSnapshots(ctx, quotes.EventSnapshotRequest{
				Symbols:  usEventSymbol,
				Category: webull.CategoryUSEvent,
			})
		})
		run("GetEventDepth", func() (any, error) {
			return quotesSvc.GetEventDepth(ctx, quotes.EventDepthRequest{
				Symbol:   usEventSymbol,
				Category: webull.CategoryUSEvent,
				Depth:    1, // deeper L2 requires a market-data subscription
			})
		})
	} else {
		fmt.Printf("(skipping crypto/futures/option/event quotes — US only, region=%s)\n\n", region)
	}

	// ------------------------------------------------------------------
	// 7. Company profile, analyst, funds
	// ------------------------------------------------------------------
	run("GetCompanyProfile", func() (any, error) {
		return quotesSvc.GetCompanyProfile(ctx, usStock, webull.CategoryUSStock)
	})
	run("GetAnalystTargetPrice", func() (any, error) {
		return quotesSvc.GetAnalystTargetPrice(ctx, usStock, webull.CategoryUSStock)
	})
	run("GetAnalystRating", func() (any, error) {
		return quotesSvc.GetAnalystRating(ctx, usStock, webull.CategoryUSStock)
	})

	const fundSymbol = "QQQ"
	run("GetFundBrief", func() (any, error) {
		return quotesSvc.GetFundBrief(ctx, fundSymbol, webull.CategoryUSStock)
	})
	run("GetFundHoldings", func() (any, error) {
		return quotesSvc.GetFundHoldings(ctx, fundSymbol, webull.CategoryUSStock)
	})
	run("GetFundPerformance", func() (any, error) {
		return quotesSvc.GetFundPerformance(ctx, fundSymbol, webull.CategoryUSStock)
	})

	// ------------------------------------------------------------------
	// 8. Fundamentals (institution holdings discovered via search)
	// ------------------------------------------------------------------
	run("GetFinancialsIncome", func() (any, error) {
		return quotesSvc.GetFinancialsIncome(ctx, usStock, webull.CategoryUSStock, "Q", 4)
	})
	run("GetFinancialsBalanceSheet", func() (any, error) {
		return quotesSvc.GetFinancialsBalanceSheet(ctx, usStock, webull.CategoryUSStock, "Q", 4)
	})
	run("GetCapitalFlow", func() (any, error) {
		return quotesSvc.GetCapitalFlow(ctx, usStock, webull.CategoryUSStock, 5)
	})
	run("GetEarningsCalendar", func() (any, error) {
		return quotesSvc.GetEarningsCalendar(ctx, usStock, webull.CategoryUSStock)
	})
	run("GetInsiderHoldings", func() (any, error) {
		return quotesSvc.GetInsiderHoldings(ctx, usStock, webull.CategoryUSStock, "3")
	})

	var cik string
	run("GetInstitutionSearch", func() (any, error) {
		raw, err := quotesSvc.GetInstitutionSearch(ctx, "BlackRock", "")
		if err == nil {
			cik = extractFirstID(raw, "cik", "institution_cik")
		}
		return raw, err
	})
	run("GetInstitutionHoldings", func() (any, error) {
		if cik == "" {
			return "no cik from search, skipped", nil
		}
		return quotesSvc.GetInstitutionHoldings(ctx, cik, "")
	})
	run("GetInstitutionHoldingChanges", func() (any, error) {
		if cik == "" {
			return "no cik from search, skipped", nil
		}
		return quotesSvc.GetInstitutionHoldingChanges(ctx, cik, "OPEN", 10, "")
	})

	// ------------------------------------------------------------------
	// 9. News
	// ------------------------------------------------------------------
	var newsID string
	run("GetNewsSearch", func() (any, error) {
		raw, err := quotesSvc.GetNewsSearch(ctx, quotes.NewsSearchRequest{Keyword: "apple"})
		if err == nil {
			newsID = extractFirstID(raw, "news_id", "id", "newsId")
		}
		return raw, err
	})
	run("GetNewsDetail", func() (any, error) {
		if newsID == "" {
			return "no news_id available, skipped", nil
		}
		return quotesSvc.GetNewsDetail(ctx, newsID)
	})

	// ------------------------------------------------------------------
	// 10. Community
	// ------------------------------------------------------------------
	var postID string
	run("ListPostsBySymbol", func() (any, error) {
		raw, err := quotesSvc.ListPostsBySymbol(ctx, quotes.PostsBySymbolRequest{
			Symbol:   usStock,
			Category: webull.CategoryUSStock,
		})
		if err == nil {
			postID = extractFirstID(raw, "post_id", "id", "postId")
		}
		return raw, err
	})
	run("GetPost", func() (any, error) {
		if postID == "" {
			return "no post_id available, skipped", nil
		}
		return quotesSvc.GetPost(ctx, postID)
	})
	// Write endpoints create real content; fill them in as needed:
	//
	//   svc.CreatePost(ctx, quotes.CreatePostRequest{Text: "Hello", Symbol: "AAPL", Category: webull.CategoryUSStock})
	//   svc.CreateComment(ctx, quotes.CreateCommentRequest{PostID: postID, Text: "Nice"})
}

// extractFirstID parses a raw JSON response (top-level array or {data:[...]})
// and returns the first value of any of the given id keys.
func extractFirstID(raw json.RawMessage, keys ...string) string {
	if len(raw) == 0 {
		return ""
	}
	var arr []map[string]any
	if json.Unmarshal(raw, &arr) == nil {
		return pickID(arr, keys)
	}
	var obj struct {
		Data []map[string]any `json:"data"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return pickID(obj.Data, keys)
	}
	return ""
}

func pickID(items []map[string]any, keys []string) string {
	for _, item := range items {
		for _, key := range keys {
			if v, ok := item[key]; ok {
				if s, ok := v.(string); ok && s != "" {
					return s
				}
				if f, ok := v.(float64); ok {
					return fmt.Sprintf("%.0f", f)
				}
			}
		}
	}
	return ""
}
