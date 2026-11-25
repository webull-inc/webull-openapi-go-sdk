package quotes

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// AnalystTargetPrice represents analyst target price information for a security.
type AnalystTargetPrice struct {
	Symbol             string `json:"symbol,omitempty"`
	Category           string `json:"category,omitempty"`
	Mean               string `json:"mean,omitempty"`
	Low                string `json:"low,omitempty"`
	High               string `json:"high,omitempty"`
	Median             string `json:"median,omitempty"`
	Currency           string `json:"currency,omitempty"`
	EffectiveStartDate string `json:"effective_start_date,omitempty"`
}

// GetAnalystTargetPrice returns analyst target price information for the given symbol and category.
//
// API: GET /market-data/fundamentals/analysis/target-prices/get (v3)
// Supported regions: US, HK
func (s *Service) GetAnalystTargetPrice(ctx context.Context, symbol string, category webull.Category) (*AnalystTargetPrice, error) {
	if symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"symbol":   symbol,
		"category": string(category),
	}
	var result AnalystTargetPrice
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/fundamentals/analysis/target-prices/get", query, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// AnalystRating represents analyst rating information for a security.
type AnalystRating struct {
	Symbol             string `json:"symbol,omitempty"`
	Category           string `json:"category,omitempty"`
	Number             string `json:"number,omitempty"`
	UnderPerform       string `json:"under_perform,omitempty"`
	Buy                string `json:"buy,omitempty"`
	Sell               string `json:"sell,omitempty"`
	StrongBuy          string `json:"strong_buy,omitempty"`
	Hold               string `json:"hold,omitempty"`
	EffectiveStartDate string `json:"effective_start_date,omitempty"`
}

// GetAnalystRating returns analyst rating information for the given symbol and category.
//
// API: GET /market-data/fundamentals/analysis/ratings/get (v3)
// Supported regions: US, HK
func (s *Service) GetAnalystRating(ctx context.Context, symbol string, category webull.Category) (*AnalystRating, error) {
	if symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"symbol":   symbol,
		"category": string(category),
	}
	var result AnalystRating
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/fundamentals/analysis/ratings/get", query, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
