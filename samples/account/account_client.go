// Account demo — token check, account list, balance, positions, and cash /
// transfer activities.
//
// Run: go run ./samples/account
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/webull-inc/webull-openapi-go-sdk/account"
	"github.com/webull-inc/webull-openapi-go-sdk/activity"
	samplecfg "github.com/webull-inc/webull-openapi-go-sdk/samples/config"
	"github.com/webull-inc/webull-openapi-go-sdk/webull"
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
		log.Fatalf("Init (auto handles 2FA): %v", err)
	}
	acctID := samplecfg.AccountIDWith(accountID)

	run := func(name string, fn func() (any, error)) {
		fmt.Printf("=== %s ===\n", name)
		v, err := fn()
		if err != nil {
			fmt.Printf("%s error: %v\n\n", name, err)
			return
		}
		samplecfg.Dump(name, v)
		fmt.Println()
	}

	// Account list.
	accSvc := account.NewService(c)
	run("GetAccountList", func() (any, error) {
		return accSvc.GetAccountList(ctx)
	})

	// Balance.
	run("GetBalance", func() (any, error) {
		return accSvc.GetBalance(ctx, acctID)
	})

	// Positions (simple list applies to all regions; detailed, cursor-paginated
	// position info is JP-only).
	run("GetPositions", func() (any, error) {
		return accSvc.GetPositions(ctx, acctID)
	})
	if c.Region() == webull.RegionJP {
		run("ListPositionDetails", func() (any, error) {
			return accSvc.ListPositionDetails(ctx, account.PositionDetailsRequest{
				AccountID: acctID,
			})
		})
	}

	// Cash activities (deposits, withdrawals, interest, etc.).
	actSvc := activity.NewService(c)
	run("ListCashActivities", func() (any, error) {
		return actSvc.ListCashActivities(ctx, activity.CashActivitiesRequest{
			AccountID: acctID,
		})
	})

	// Transfer activities, then detail for the most recent transfer.
	var transferID string
	run("ListTransferActivities", func() (any, error) {
		resp, err := actSvc.ListTransferActivities(ctx, activity.TransferActivitiesRequest{
			AccountID: acctID,
		})
		if err == nil && len(resp.Data) > 0 {
			transferID = resp.Data[0].TransferID
		}
		return resp, err
	})
	run("GetTransferActivityDetail", func() (any, error) {
		if transferID == "" {
			return "no transfer activity records, skipped", nil
		}
		return actSvc.GetTransferActivityDetail(ctx, acctID, transferID)
	})
}
