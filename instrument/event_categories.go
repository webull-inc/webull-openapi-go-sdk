package instrument

import (
	"context"
	"encoding/json"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// EventCategory represents an event contract category.
type EventCategory struct {
	CategoryID   json.Number `json:"category_id,omitempty"`
	CategoryCode string      `json:"category_code,omitempty"`
	CategoryName string      `json:"category_name,omitempty"`
}

// GetEventCategories returns all available event contract categories.
//
// API: GET /trading/instruments/event-contracts/categories/list (v3)
// Supported regions: US
func (s *Service) GetEventCategories(ctx context.Context) ([]EventCategory, error) {
	var categories []EventCategory
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/event-contracts/categories/list", nil, &categories)
	if err != nil {
		return nil, err
	}
	return categories, nil
}
