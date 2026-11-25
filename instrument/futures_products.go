package instrument

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// FuturesProduct represents a futures product code (e.g. ES, NQ).
type FuturesProduct struct {
	Code string `json:"code,omitempty"`
	Name string `json:"name,omitempty"`
}

// FuturesProductsRequest holds parameters for GetFuturesProducts.
type FuturesProductsRequest struct {
	Category       webull.Category
	ProductClassID string
}

// GetFuturesProducts returns a list of futures product codes for the given
// category, optionally filtered by product class.
//
// API: GET /trading/instruments/futures/product-codes/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesProducts(ctx context.Context, req FuturesProductsRequest) ([]FuturesProduct, error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"category": string(req.Category),
	}
	if req.ProductClassID != "" {
		query["product_class_id"] = req.ProductClassID
	}
	var products []FuturesProduct
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/futures/product-codes/list", query, &products)
	if err != nil {
		return nil, err
	}
	return products, nil
}

// FuturesProductClass represents a futures product class.
type FuturesProductClass struct {
	ProductClassID   int    `json:"product_class_id,omitempty"`
	ProductClassName string `json:"product_class_name,omitempty"`
}

// GetFuturesProductClasses returns a list of futures product classes for the given category.
//
// API: GET /trading/instruments/futures/product-classes/list (v3)
// Supported regions: US, HK, JP
func (s *Service) GetFuturesProductClasses(ctx context.Context, category webull.Category) ([]FuturesProductClass, error) {
	if category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{
		"category": string(category),
	}
	var classes []FuturesProductClass
	err := s.client.DoGet(ctx, webull.ModuleQuotes, "/trading/instruments/futures/product-classes/list", query, &classes)
	if err != nil {
		return nil, err
	}
	return classes, nil
}
