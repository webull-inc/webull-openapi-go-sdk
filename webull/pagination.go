package webull

import "encoding/json"

// PageRequest carries the cursor-pagination input shared by the cursor-paginated
// list endpoints. An empty PaginationKey requests the first page; echo the
// PaginationKey returned by the previous page to fetch the next one.
type PageRequest struct {
	// PaginationKey is the opaque cursor returned by the previous page.
	// Empty means "first page".
	PaginationKey string
}

// PaginatedResult is the generic cursor-pagination response wrapper used by
// the cursor-paginated list endpoints. When PaginationKey is empty there are no
// more pages; otherwise pass it back as the PaginationKey of the next request.
//
// The API returns the cursor as "pagination_key"; some gateways emit the
// camelCase "paginationKey". UnmarshalJSON accepts either.
type PaginatedResult[T any] struct {
	Data          []T    `json:"data"`
	PaginationKey string `json:"pagination_key"`
}

// HasNext reports whether another page is available.
func (p PaginatedResult[T]) HasNext() bool { return p.PaginationKey != "" }

// UnmarshalJSON decodes the paginated envelope, accepting both the snake_case
// "pagination_key" and the camelCase "paginationKey" cursor field names.
func (p *PaginatedResult[T]) UnmarshalJSON(b []byte) error {
	var raw struct {
		Data             []T    `json:"data"`
		PaginationKey    string `json:"pagination_key"`
		PaginationKeyAlt string `json:"paginationKey"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	p.Data = raw.Data
	p.PaginationKey = raw.PaginationKey
	if p.PaginationKey == "" {
		p.PaginationKey = raw.PaginationKeyAlt
	}
	return nil
}

// ApplyPaginationKey adds the pagination_key query param when non-empty.
// Service packages use this to build list query maps consistently.
func ApplyPaginationKey(query map[string]string, paginationKey string) {
	if paginationKey != "" {
		query["pagination_key"] = paginationKey
	}
}

// NextPaginationKey extracts the cursor from a raw paginated JSON body (the
// kind returned by the fundamentals, news and community list endpoints, which
// hand back json.RawMessage). It accepts either the snake_case
// "pagination_key" or the camelCase "paginationKey" field and returns "" when
// there is no next page or the body is not a JSON object. Pass the result back
// as the next paginationKey argument to fetch the following page.
func NextPaginationKey(raw []byte) string {
	var env struct {
		PaginationKey    string `json:"pagination_key"`
		PaginationKeyAlt string `json:"paginationKey"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return ""
	}
	if env.PaginationKey != "" {
		return env.PaginationKey
	}
	return env.PaginationKeyAlt
}
