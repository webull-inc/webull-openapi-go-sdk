package quotes

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// Fundamentals response payloads vary widely by endpoint and currency/market.
// To avoid lossy fixed structs, these methods return the raw JSON body
// (json.RawMessage) so callers can decode into their own types.

func (s *Service) fundamentalsGet(ctx context.Context, path string, query map[string]string) (json.RawMessage, error) {
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleAPI, path, query, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// validateSymbolCategory checks the symbol and category every symbol-based
// fundamentals endpoint needs. category is required: a silent
// US_STOCK default would return US data to HK or JP callers.
func validateSymbolCategory(symbol string, category webull.Category) error {
	if symbol == "" {
		return &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if category == "" {
		return &webull.ValidationError{Field: "category", Message: "required"}
	}
	return nil
}

func symbolCategoryQuery(symbol string, category webull.Category) map[string]string {
	return map[string]string{"symbol": symbol, "category": string(category)}
}

// GetCapitalFlow queries the capital flow distribution for a stock.
//
// API: GET /market-data/fundamentals/capital-flows/get (v3)
func (s *Service) GetCapitalFlow(ctx context.Context, symbol string, category webull.Category, count int) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	if count > 0 {
		q["count"] = strconv.Itoa(count)
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/capital-flows/get", q)
}

// GetIndustryComparison queries industry comparison data for a stock.
//
// API: GET /market-data/fundamentals/industry-comparisons/get (v3)
func (s *Service) GetIndustryComparison(ctx context.Context, symbol string, category webull.Category, sortBy string) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	if sortBy != "" {
		q["sort_by"] = sortBy
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/industry-comparisons/get", q)
}

// GetSecFilings queries SEC filings for a stock (US only, last 3 years).
//
// API: GET /market-data/fundamentals/filings/list (v3)
func (s *Service) GetSecFilings(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/filings/list", symbolCategoryQuery(symbol, category))
}

// GetEarningsCalendar queries the earnings calendar for a stock.
//
// API: GET /market-data/fundamentals/earnings-calendars/list (v3)
func (s *Service) GetEarningsCalendar(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/earnings-calendars/list", symbolCategoryQuery(symbol, category))
}

// GetDividendCalendar queries the dividend calendar for a stock.
//
// API: GET /market-data/fundamentals/dividend-calendars/list (v3)
func (s *Service) GetDividendCalendar(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/dividend-calendars/list", symbolCategoryQuery(symbol, category))
}

// GetFundSplits queries fund split information.
//
// API: GET /market-data/fundamentals/fund-splits/get (v3)
func (s *Service) GetFundSplits(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-splits/get", symbolCategoryQuery(symbol, category))
}

// GetFundRating queries fund rating information.
//
// API: GET /market-data/fundamentals/fund-ratings/get (v3)
func (s *Service) GetFundRating(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-ratings/get", symbolCategoryQuery(symbol, category))
}

// GetFundPerformance queries fund performance information.
//
// API: GET /market-data/fundamentals/fund-performances/get (v3)
func (s *Service) GetFundPerformance(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-performances/get", symbolCategoryQuery(symbol, category))
}

// GetFundNetValue queries fund net value history.
//
// API: GET /market-data/fundamentals/fund-net-values/get (v3)
func (s *Service) GetFundNetValue(ctx context.Context, symbol string, category webull.Category, lastDate string, count int) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	if lastDate != "" {
		q["last_date"] = lastDate
	}
	if count > 0 {
		q["count"] = strconv.Itoa(count)
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-net-values/get", q)
}

// GetFundHoldings queries fund holdings.
//
// API: GET /market-data/fundamentals/fund-holdings/get (v3)
func (s *Service) GetFundHoldings(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-holdings/get", symbolCategoryQuery(symbol, category))
}

// GetFundFiles queries fund files.
//
// API: GET /market-data/fundamentals/fund-files/get (v3)
func (s *Service) GetFundFiles(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-files/get", symbolCategoryQuery(symbol, category))
}

// ListFundDividends queries fund dividends using cursor pagination.
//
// API: GET /market-data/fundamentals/fund-dividends/get (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) ListFundDividends(ctx context.Context, symbol string, category webull.Category, paginationKey string) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	webull.ApplyPaginationKey(q, paginationKey)
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-dividends/get", q)
}

// GetFundBrief queries fund brief information.
//
// API: GET /market-data/fundamentals/fund-brief/get (v3)
func (s *Service) GetFundBrief(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-brief/get", symbolCategoryQuery(symbol, category))
}

// GetFundAllocation queries fund allocation.
//
// API: GET /market-data/fundamentals/fund-allocations/get (v3)
func (s *Service) GetFundAllocation(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/fund-allocations/get", symbolCategoryQuery(symbol, category))
}

// financialsGet handles the four financial-statement endpoints that share the
// symbol/category/type/count query shape.
func (s *Service) financialsGet(ctx context.Context, path, symbol string, category webull.Category, statementType string, count int) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	if statementType != "" {
		q["type"] = statementType
	}
	if count > 0 {
		q["count"] = strconv.Itoa(count)
	}
	return s.fundamentalsGet(ctx, path, q)
}

// GetFinancialsIndicators queries financial indicators.
//
// API: GET /market-data/fundamentals/indicators/get (v3)
func (s *Service) GetFinancialsIndicators(ctx context.Context, symbol string, category webull.Category, statementType string, count int) (json.RawMessage, error) {
	return s.financialsGet(ctx, "/market-data/fundamentals/indicators/get", symbol, category, statementType, count)
}

// GetFinancialsIncome queries income statements.
//
// API: GET /market-data/fundamentals/income-statements/get (v3)
func (s *Service) GetFinancialsIncome(ctx context.Context, symbol string, category webull.Category, statementType string, count int) (json.RawMessage, error) {
	return s.financialsGet(ctx, "/market-data/fundamentals/income-statements/get", symbol, category, statementType, count)
}

// GetFinancialsCashflow queries cash flow statements.
//
// API: GET /market-data/fundamentals/cash-flows/get (v3)
func (s *Service) GetFinancialsCashflow(ctx context.Context, symbol string, category webull.Category, statementType string, count int) (json.RawMessage, error) {
	return s.financialsGet(ctx, "/market-data/fundamentals/cash-flows/get", symbol, category, statementType, count)
}

// GetFinancialsBalanceSheet queries balance sheets.
//
// API: GET /market-data/fundamentals/balance-sheets/get (v3)
func (s *Service) GetFinancialsBalanceSheet(ctx context.Context, symbol string, category webull.Category, statementType string, count int) (json.RawMessage, error) {
	return s.financialsGet(ctx, "/market-data/fundamentals/balance-sheets/get", symbol, category, statementType, count)
}

// GetFinancialsAlert queries financial alerts.
//
// API: GET /market-data/fundamentals/financial-alerts/get (v3)
func (s *Service) GetFinancialsAlert(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/financial-alerts/get", symbolCategoryQuery(symbol, category))
}

// GetForecastEps queries forecast EPS.
//
// API: GET /market-data/fundamentals/forecast-eps/get (v3)
func (s *Service) GetForecastEps(ctx context.Context, symbol string, category webull.Category) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/forecast-eps/get", symbolCategoryQuery(symbol, category))
}

// GetInstitutionSearch searches institutions by keyword using cursor pagination.
//
// API: GET /market-data/fundamentals/institutions/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetInstitutionSearch(ctx context.Context, keyword, paginationKey string) (json.RawMessage, error) {
	if keyword == "" {
		return nil, &webull.ValidationError{Field: "keyword", Message: "required"}
	}
	q := map[string]string{"keyword": keyword}
	webull.ApplyPaginationKey(q, paginationKey)
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/institutions/list", q)
}

// GetInstitutionHoldings queries an institution's holdings using cursor pagination.
//
// API: GET /market-data/fundamentals/institutions/holdings/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetInstitutionHoldings(ctx context.Context, cik, paginationKey string) (json.RawMessage, error) {
	if err := validateCik(cik); err != nil {
		return nil, err
	}
	q := map[string]string{"cik": cik}
	webull.ApplyPaginationKey(q, paginationKey)
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/institutions/holdings/list", q)
}

// GetInstitutionHoldingChanges queries an institution's holding changes using
// cursor pagination.
//
// API: GET /market-data/fundamentals/institutions/holding-changes/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetInstitutionHoldingChanges(ctx context.Context, cik, position string, count int, paginationKey string) (json.RawMessage, error) {
	if err := validateCik(cik); err != nil {
		return nil, err
	}
	q := map[string]string{"cik": cik}
	if position != "" {
		q["position"] = position
	}
	if count > 0 {
		q["count"] = strconv.Itoa(count)
	}
	webull.ApplyPaginationKey(q, paginationKey)
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/institutions/holding-changes/list", q)
}

// GetInsiderTransactions queries insider transactions using cursor pagination.
//
// API: GET /market-data/fundamentals/insider-transactions/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetInsiderTransactions(ctx context.Context, symbol string, category webull.Category, side, paginationKey string) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	if side != "" {
		q["side"] = side
	}
	webull.ApplyPaginationKey(q, paginationKey)
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/insider-transactions/list", q)
}

// GetInsiderHoldings queries insider holdings.
//
// API: GET /market-data/fundamentals/insider-holdings/get (v3)
func (s *Service) GetInsiderHoldings(ctx context.Context, symbol string, category webull.Category, compareMonths string) (json.RawMessage, error) {
	if err := validateSymbolCategory(symbol, category); err != nil {
		return nil, err
	}
	q := symbolCategoryQuery(symbol, category)
	if compareMonths != "" {
		q["compare_months"] = compareMonths
	}
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/insider-holdings/get", q)
}

// EconomicCalendarsRequest holds parameters for GetEconomicCalendars.
type EconomicCalendarsRequest struct {
	Region        string
	StartDate     string
	EndDate       string
	PaginationKey string
}

// GetEconomicCalendars queries economic calendars using cursor pagination.
//
// API: GET /market-data/fundamentals/economic-calendars/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) GetEconomicCalendars(ctx context.Context, req EconomicCalendarsRequest) (json.RawMessage, error) {
	if err := validateDateRange(req.StartDate, req.EndDate, economicCalendarMaxDays); err != nil {
		return nil, err
	}
	q := map[string]string{}
	if req.Region != "" {
		q["region"] = req.Region
	}
	if req.StartDate != "" {
		q["start_date"] = req.StartDate
	}
	if req.EndDate != "" {
		q["end_date"] = req.EndDate
	}
	webull.ApplyPaginationKey(q, req.PaginationKey)
	return s.fundamentalsGet(ctx, "/market-data/fundamentals/economic-calendars/list", q)
}
