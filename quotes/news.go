package quotes

import (
	"context"
	"encoding/json"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// News response payloads vary by endpoint; these methods return the raw JSON
// body so callers can decode into their own types.

// NewsSearchRequest holds parameters for GetNewsSearch.
type NewsSearchRequest struct {
	Keyword       string
	StartDate     string
	EndDate       string
	PaginationKey string
}

// GetNewsSearch searches news by keyword using cursor pagination.
//
// API: GET /market-data/news/search/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetNewsSearch(ctx context.Context, req NewsSearchRequest) (json.RawMessage, error) {
	if req.Keyword == "" {
		return nil, &webull.ValidationError{Field: "keyword", Message: "required"}
	}
	if err := validateDateRange(req.StartDate, req.EndDate, 0); err != nil {
		return nil, err
	}
	q := map[string]string{"keyword": req.Keyword}
	if req.StartDate != "" {
		q["start_date"] = req.StartDate
	}
	if req.EndDate != "" {
		q["end_date"] = req.EndDate
	}
	webull.ApplyPaginationKey(q, req.PaginationKey)
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/news/search/list", q, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetNewsDetail returns the detail of a single news item.
//
// API: GET /market-data/news/detail/get (v3)
func (s *Service) GetNewsDetail(ctx context.Context, newsID string) (json.RawMessage, error) {
	if newsID == "" {
		return nil, &webull.ValidationError{Field: "news_id", Message: "required"}
	}
	q := map[string]string{"news_id": newsID}
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/news/detail/get", q, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// StockNewsRequest holds parameters for GetStockNews.
type StockNewsRequest struct {
	Symbol        string
	Category      webull.Category
	Sentiment     string
	PaginationKey string
}

// defaultNewsCategory is used by GetStockNews when Category is empty.
const defaultNewsCategory = webull.CategoryUSStock

// GetStockNews returns news for a stock using cursor pagination. An empty
// Category defaults to US_STOCK; set it explicitly
// for non-US symbols.
//
// API: GET /market-data/news/stock-news/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetStockNews(ctx context.Context, req StockNewsRequest) (json.RawMessage, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	category := req.Category
	if category == "" {
		category = defaultNewsCategory
	}
	q := map[string]string{"symbol": req.Symbol, "category": string(category)}
	if req.Sentiment != "" {
		q["sentiment"] = req.Sentiment
	}
	webull.ApplyPaginationKey(q, req.PaginationKey)
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/news/stock-news/list", q, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
