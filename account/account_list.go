package account

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// Account represents a Webull trading account.
type Account struct {
	UserID        string `json:"user_id"`
	AccountID     string `json:"account_id"`
	AccountNumber string `json:"account_number"`
	AccountType   string `json:"account_type"`
	AccountClass  string `json:"account_class"`
	AccountLabel  string `json:"account_label"`
}

// GetAccountList returns all accounts associated with the current app key.
//
// API: GET /trading/accounts/list (v3)
// Supported regions: HK, US, JP, SG, TH, AU, MY, UK, BR, MX, ZA, EU
func (s *Service) GetAccountList(ctx context.Context) ([]Account, error) {
	var accounts []Account
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/accounts/list", nil, &accounts)
	if err != nil {
		return nil, err
	}
	return accounts, nil
}
