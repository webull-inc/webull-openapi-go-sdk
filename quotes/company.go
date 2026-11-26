package quotes

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// CompanyProfile represents company profile information.
type CompanyProfile struct {
	Symbol         string   `json:"symbol,omitempty"`
	Category       string   `json:"category,omitempty"`
	CompanyName    string   `json:"company_name,omitempty"`
	EstablishDate  string   `json:"establish_date,omitempty"`
	ExhibitionCode string   `json:"exhibition_code,omitempty"`
	Profile        string   `json:"profile,omitempty"`
	Employees      string   `json:"employees,omitempty"`
	Address        string   `json:"address,omitempty"`
	CEO            string   `json:"ceo,omitempty"`
	Industries     []string `json:"industries,omitempty"`
}

// GetCompanyProfile returns company profile information for the given symbol and category.
//
// API: GET /market-data/fundamentals/company-profiles/get (v3)
// Supported regions: US, HK
func (s *Service) GetCompanyProfile(ctx context.Context, symbol string, category webull.Category) (*CompanyProfile, error) {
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
	var profile CompanyProfile
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/fundamentals/company-profiles/get", query, &profile)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}
