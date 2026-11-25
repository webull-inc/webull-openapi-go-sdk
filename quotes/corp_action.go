package quotes

import (
	"context"
	"fmt"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// CorpAction represents a corporate action event (e.g. stock split).
type CorpAction struct {
	InstrumentID string `json:"instrument_id,omitempty"`
	Symbol       string `json:"symbol,omitempty"`
	EventType    string `json:"event_type,omitempty"`
	ExDate       string `json:"ex_date,omitempty"`
	RecordDate   string `json:"record_date,omitempty"`
	PayDate      string `json:"pay_date,omitempty"`
	Ratio        string `json:"ratio,omitempty"`
	FromFactor   string `json:"from_factor,omitempty"`
	ToFactor     string `json:"to_factor,omitempty"`
	UpdateTime   string `json:"update_time,omitempty"`
}

// CorpActionRequest holds parameters for GetCorpAction.
type CorpActionRequest struct {
	// InstrumentIDs is a comma-separated list of instrument ids (max 100).
	InstrumentIDs string
	// EventTypes is a comma-separated list of event types.
	EventTypes string
	// StartDate / EndDate bound the event window (UTC, yyyy-MM-dd).
	StartDate string
	EndDate   string
	// PageNumber is the 1-based page index (defaults to first page).
	PageNumber int
	// PageSize is the entries per page (default 20, max 200).
	PageSize int
	// LastUpdateTime filters incremental updates (UTC, yyyy-MM-dd HH:mm:ss).
	LastUpdateTime string
}

// GetCorpAction queries corporate action events (stock splits / reverse splits),
// including past and upcoming events (JP only).
//
// API: GET /instrument/corp-action (v3)
// Supported regions: JP only (not checked by the SDK; other regions are rejected by the server)
func (s *Service) GetCorpAction(ctx context.Context, req CorpActionRequest) ([]CorpAction, error) {
	if req.InstrumentIDs == "" {
		return nil, &webull.ValidationError{Field: "instrument_ids", Message: "required"}
	}
	if req.EventTypes == "" {
		return nil, &webull.ValidationError{Field: "event_types", Message: "required"}
	}
	query := map[string]string{
		"instrument_ids": req.InstrumentIDs,
		"event_types":    req.EventTypes,
	}
	if req.StartDate != "" {
		query["start_date"] = req.StartDate
	}
	if req.EndDate != "" {
		query["end_date"] = req.EndDate
	}
	if req.PageNumber > 0 {
		query["page_number"] = fmt.Sprintf("%d", req.PageNumber)
	}
	if req.PageSize > 0 {
		query["page_size"] = fmt.Sprintf("%d", req.PageSize)
	}
	if req.LastUpdateTime != "" {
		query["last_update_time"] = req.LastUpdateTime
	}

	var actions []CorpAction
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/instrument/corp-action", query, &actions)
	if err != nil {
		return nil, err
	}
	return actions, nil
}
