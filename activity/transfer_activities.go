package activity

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// TransferActivity is the summary view of a transfer record returned by
// ListTransferActivities.
type TransferActivity struct {
	AccountID              string `json:"account_id,omitempty"`
	TransferMethod         string `json:"transfer_method,omitempty"`
	TransferID             string `json:"transfer_id,omitempty"`
	Direction              string `json:"direction,omitempty"`
	Status                 string `json:"status,omitempty"`
	FailureReason          string `json:"failure_reason,omitempty"`
	AcatsAssociatedNumber  string `json:"acats_associated_number,omitempty"`
	AcatsTransferTypes     string `json:"acats_transfer_types,omitempty"`
	CreateTime             string `json:"create_time,omitempty"`
	UpdateTime             string `json:"update_time,omitempty"`
	TransferSettlementDate string `json:"transfer_settlement_date,omitempty"`
}

// TransferContraBroker holds the counterparty broker details of a transfer.
type TransferContraBroker struct {
	BrokerName    string `json:"broker_name,omitempty"`
	DtcNumber     string `json:"dtc_number,omitempty"`
	AccountType   string `json:"account_type,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
}

// TransferCashInfo represents a cash leg of a transfer.
type TransferCashInfo struct {
	Amount         string `json:"amount,omitempty"`
	Currency       string `json:"currency,omitempty"`
	SettlementDate string `json:"settlement_date,omitempty"`
}

// TransferPositionInfo represents a position leg of a transfer.
// AssetType is one of EQUITY, OPTION, FUTURES, CRYPTO, EVENT, MUTUAL_FUND, BOND.
type TransferPositionInfo struct {
	AssetType      string `json:"asset_type,omitempty"`
	Symbol         string `json:"symbol,omitempty"`
	Name           string `json:"name,omitempty"`
	Cusip          string `json:"cusip,omitempty"`
	Quantity       string `json:"quantity,omitempty"`
	FeeQuantity    string `json:"fee_quantity,omitempty"`
	TotalQuantity  string `json:"total_quantity,omitempty"`
	TransferPrice  string `json:"transfer_price,omitempty"`
	SettlementDate string `json:"settlement_date,omitempty"`
}

// TransferActivityDetail is the full detail view of a transfer record returned
// by GetTransferActivityDetail. It extends the summary with cash/position legs
// and ACATS/crypto specifics.
type TransferActivityDetail struct {
	AccountID              string                 `json:"account_id,omitempty"`
	TransferMethod         string                 `json:"transfer_method,omitempty"`
	TransferID             string                 `json:"transfer_id,omitempty"`
	Direction              string                 `json:"direction,omitempty"`
	Status                 string                 `json:"status,omitempty"`
	FailureReason          string                 `json:"failure_reason,omitempty"`
	AcatsControlNumber     string                 `json:"acats_control_number,omitempty"`
	AcatsAssociatedNumber  string                 `json:"acats_associated_number,omitempty"`
	AcatsTransferTypes     string                 `json:"acats_transfer_types,omitempty"`
	ContraBroker           *TransferContraBroker  `json:"contra_broker,omitempty"`
	CryptoTransactionHash  string                 `json:"crypto_transaction_hash,omitempty"`
	CryptoFromAddress      string                 `json:"crypto_from_address,omitempty"`
	CryptoToAddress        string                 `json:"crypto_to_address,omitempty"`
	Cash                   []TransferCashInfo     `json:"cash,omitempty"`
	Positions              []TransferPositionInfo `json:"positions,omitempty"`
	CreateTime             string                 `json:"create_time,omitempty"`
	UpdateTime             string                 `json:"update_time,omitempty"`
	TransferSettlementDate string                 `json:"transfer_settlement_date,omitempty"`
}

// TransferActivitiesRequest holds parameters for ListTransferActivities.
type TransferActivitiesRequest struct {
	AccountID          string
	TransferMethod     string
	Direction          string
	Status             string
	AcatsTransferTypes string
	StartTime          string
	EndTime            string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListTransferActivities queries transfer records (ACATS / crypto) using cursor
// pagination, ordered by create time descending. Returns summary views; call
// GetTransferActivityDetail for full details.
//
// API: GET /trading/activities/transfer-activities/list (v3)
// Supported regions: US only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) ListTransferActivities(ctx context.Context, req TransferActivitiesRequest) (*webull.PaginatedResult[TransferActivity], error) {
	if req.AccountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	query := map[string]string{
		"account_id": req.AccountID,
	}
	if req.TransferMethod != "" {
		query["transfer_method"] = req.TransferMethod
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	if req.Status != "" {
		query["status"] = req.Status
	}
	if req.AcatsTransferTypes != "" {
		query["acats_transfer_types"] = req.AcatsTransferTypes
	}
	if req.StartTime != "" {
		query["start_time"] = req.StartTime
	}
	if req.EndTime != "" {
		query["end_time"] = req.EndTime
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[TransferActivity]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/activities/transfer-activities/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTransferActivityDetail returns the full detail of a single transfer record.
//
// API: GET /trading/activities/transfer-activities/get (v3)
// Supported regions: US only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) GetTransferActivityDetail(ctx context.Context, accountID, transferID string) (*TransferActivityDetail, error) {
	if accountID == "" {
		return nil, &webull.ValidationError{Field: "account_id", Message: "required"}
	}
	if transferID == "" {
		return nil, &webull.ValidationError{Field: "transfer_id", Message: "required"}
	}
	query := map[string]string{
		"account_id":  accountID,
		"transfer_id": transferID,
	}
	var resp TransferActivityDetail
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/trading/activities/transfer-activities/get", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
