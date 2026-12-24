package quotes

import (
	"context"
	"strconv"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// ScreenerStock represents a stock entry returned by the screener ranking APIs.
type ScreenerStock struct {
	InstrumentID      string `json:"instrument_id,omitempty"`
	Symbol            string `json:"symbol,omitempty"`
	Name              string `json:"name,omitempty"`
	ExchangeCode      string `json:"exchange_code,omitempty"`
	CurrencyCode      string `json:"currency_code,omitempty"`
	PreClose          string `json:"pre_close,omitempty"`
	Open              string `json:"open,omitempty"`
	High              string `json:"high,omitempty"`
	Low               string `json:"low,omitempty"`
	Close             string `json:"close,omitempty"`
	Price             string `json:"price,omitempty"`
	Change            string `json:"change,omitempty"`
	ChangeRatio       string `json:"change_ratio,omitempty"`
	Volume            string `json:"volume,omitempty"`
	Turnover          string `json:"turnover,omitempty"`
	TurnoverRate      string `json:"turnover_rate,omitempty"`
	MarketValue       string `json:"market_value,omitempty"`
	Amplitude         string `json:"amplitude,omitempty"`
	RelativeVolume10d string `json:"relative_volume_10d,omitempty"`
	PeTtm             string `json:"pe_ttm,omitempty"`
}

// GainersLosersRequest holds parameters for ListGainersLosers.
// The ranking is not paginated and returns the top results.
type GainersLosersRequest struct {
	// RankType is the time dimension (e.g. DAY_1); defaults server-side.
	RankType string
	Category webull.Category
	SortBy   string
	// Direction DESC for gainers, ASC for losers.
	Direction string
}

// ListGainersLosers returns stocks ranked by price change percentage.
//
// API: GET /market-data/screeners/gainers-losers/list (v3)
func (s *Service) ListGainersLosers(ctx context.Context, req GainersLosersRequest) ([]ScreenerStock, error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{"category": string(req.Category)}
	if req.RankType != "" {
		query["rank_type"] = req.RankType
	}
	if req.SortBy != "" {
		query["sort_by"] = req.SortBy
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	var resp []ScreenerStock
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/gainers-losers/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// MostActiveRequest holds parameters for ListMostActive.
type MostActiveRequest struct {
	Category  webull.Category
	RankType  string
	SortBy    string
	Direction string
}

// ListMostActive returns the most active stocks ranking.
//
// API: GET /market-data/screeners/top-actives/list (v3)
func (s *Service) ListMostActive(ctx context.Context, req MostActiveRequest) ([]ScreenerStock, error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{"category": string(req.Category)}
	if req.RankType != "" {
		query["rank_type"] = req.RankType
	}
	if req.SortBy != "" {
		query["sort_by"] = req.SortBy
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	var resp []ScreenerStock
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/top-actives/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// HighDividendRequest holds parameters for ListHighDividend.
type HighDividendRequest struct {
	Category  webull.Category
	SortBy    string
	Direction string
}

// ListHighDividend returns the high-dividend stock ranking.
//
// API: GET /market-data/screeners/high-dividend-ranks/list (v3)
func (s *Service) ListHighDividend(ctx context.Context, req HighDividendRequest) ([]ScreenerStock, error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{"category": string(req.Category)}
	if req.SortBy != "" {
		query["sort_by"] = req.SortBy
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	var resp []ScreenerStock
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/high-dividend-ranks/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Week52HighLowRequest holds parameters for List52WeekHighLow.
type Week52HighLowRequest struct {
	Category  webull.Category
	RankType  string
	SortBy    string
	Direction string
}

// List52WeekHighLow returns the 52-week high/low ranking.
//
// API: GET /market-data/screeners/week52-high-low/list (v3)
func (s *Service) List52WeekHighLow(ctx context.Context, req Week52HighLowRequest) ([]ScreenerStock, error) {
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	query := map[string]string{"category": string(req.Category)}
	if req.RankType != "" {
		query["rank_type"] = req.RankType
	}
	if req.SortBy != "" {
		query["sort_by"] = req.SortBy
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	var resp []ScreenerStock
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/week52-high-low/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// MarketSector represents a market sector ranking entry.
type MarketSector struct {
	SectorID    string `json:"sector_id,omitempty"`
	Name        string `json:"name,omitempty"`
	ChangeRatio string `json:"change_ratio,omitempty"`
	Volume      string `json:"volume,omitempty"`
	Turnover    string `json:"turnover,omitempty"`
	MarketValue string `json:"market_value,omitempty"`
	StockCount  string `json:"stock_count,omitempty"`
}

// MarketSectorsRequest holds parameters for ListMarketSectors.
type MarketSectorsRequest struct {
	Category  webull.Category
	AggType   string
	Period    string
	Direction string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListMarketSectors returns market sector rankings using cursor pagination.
//
// API: GET /market-data/screeners/market-sectors/list (v3)
func (s *Service) ListMarketSectors(ctx context.Context, req MarketSectorsRequest) (*webull.PaginatedResult[MarketSector], error) {
	query := map[string]string{}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.AggType != "" {
		query["agg_type"] = req.AggType
	}
	if req.Period != "" {
		query["period"] = req.Period
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[MarketSector]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/market-sectors/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// MarketSectorsDetailRequest holds parameters for ListMarketSectorsDetail.
type MarketSectorsDetailRequest struct {
	SectorID  string
	Category  webull.Category
	Period    string
	SortBy    string
	Direction string
	// PaginationKey is the cursor from the previous page; empty for the first page.
	PaginationKey string
}

// ListMarketSectorsDetail returns the constituents of a market sector using
// cursor pagination.
//
// API: GET /market-data/screeners/market-sectors/get (v3)
func (s *Service) ListMarketSectorsDetail(ctx context.Context, req MarketSectorsDetailRequest) (*webull.PaginatedResult[ScreenerStock], error) {
	if req.SectorID == "" {
		return nil, &webull.ValidationError{Field: "sector_id", Message: "required"}
	}
	query := map[string]string{"sector_id": req.SectorID}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Period != "" {
		query["period"] = req.Period
	}
	if req.SortBy != "" {
		query["sort_by"] = req.SortBy
	}
	if req.Direction != "" {
		query["direction"] = req.Direction
	}
	webull.ApplyPaginationKey(query, req.PaginationKey)

	var resp webull.PaginatedResult[ScreenerStock]
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/market-sectors/get", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// FearGreedIndex represents the market fear & greed index value.
type FearGreedIndex struct {
	Category string `json:"category,omitempty"`
	Value    string `json:"value,omitempty"`
	Level    string `json:"level,omitempty"`
	Date     string `json:"date,omitempty"`
}

// GetFearAndGreedIndex returns the market fear & greed index.
//
// API: GET /market-data/screeners/fear-greed-indexes/get (v3)
func (s *Service) GetFearAndGreedIndex(ctx context.Context, category webull.Category) (*FearGreedIndex, error) {
	query := map[string]string{}
	if category != "" {
		query["category"] = string(category)
	}
	var resp FearGreedIndex
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/fear-greed-indexes/get", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UnusualActivity represents a single stock unusual-activity alert.
type UnusualActivity struct {
	Symbol    string `json:"symbol,omitempty"`
	Category  string `json:"category,omitempty"`
	AlertType string `json:"alert_type,omitempty"`
	Time      string `json:"time,omitempty"`
	Price     string `json:"price,omitempty"`
	Volume    string `json:"volume,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// UnusualActivitiesRequest holds parameters for GetStockUnusualActivities.
type UnusualActivitiesRequest struct {
	Symbol                string
	Category              webull.Category
	Count                 int
	AlertTypes            string
	ExtendedHoursRequired bool
}

// GetStockUnusualActivities returns unusual trading activity alerts for a stock.
//
// API: GET /market-data/screeners/unusual-activities/list (v3)
func (s *Service) GetStockUnusualActivities(ctx context.Context, req UnusualActivitiesRequest) ([]UnusualActivity, error) {
	if err := validateUnusualCount(req.Count); err != nil {
		return nil, err
	}
	query := map[string]string{}
	if req.Symbol != "" {
		query["symbol"] = req.Symbol
	}
	if req.Category != "" {
		query["category"] = string(req.Category)
	}
	if req.Count > 0 {
		query["count"] = strconv.Itoa(req.Count)
	}
	if req.AlertTypes != "" {
		query["alert_types"] = req.AlertTypes
	}
	if req.ExtendedHoursRequired {
		query["extended_hours_required"] = "true"
	}
	var resp []UnusualActivity
	err := s.client.DoGet(ctx, webull.ModuleAPI, "/market-data/screeners/unusual-activities/list", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
