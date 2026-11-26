package quotes

import (
	"context"
	"encoding/json"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// Community response payloads vary by endpoint; these methods return the raw
// JSON body so callers can decode into their own types.

// CreatePostRequest holds parameters for CreatePost.
type CreatePostRequest struct {
	Text     string          `json:"text"`
	Symbol   string          `json:"symbol,omitempty"`
	Category webull.Category `json:"category,omitempty"`
}

// CreatePost creates a plain-text community post.
//
// API: POST /market-data/communities/posts/create (v3)
func (s *Service) CreatePost(ctx context.Context, req CreatePostRequest) (json.RawMessage, error) {
	if req.Text == "" {
		return nil, &webull.ValidationError{Field: "text", Message: "required"}
	}
	var resp json.RawMessage
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/communities/posts/create", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateCommentRequest holds parameters for CreateComment.
type CreateCommentRequest struct {
	PostID string `json:"post_id"`
	Text   string `json:"text"`
}

// CreateComment creates a plain-text comment on an existing community post.
//
// API: POST /market-data/communities/comments/create (v3)
func (s *Service) CreateComment(ctx context.Context, req CreateCommentRequest) (json.RawMessage, error) {
	if req.PostID == "" {
		return nil, &webull.ValidationError{Field: "post_id", Message: "required"}
	}
	if req.Text == "" {
		return nil, &webull.ValidationError{Field: "text", Message: "required"}
	}
	var resp json.RawMessage
	if err := s.client.DoPost(ctx, webull.ModuleQuotes, "/market-data/communities/comments/create", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ListHotStocks returns the community hot-stock rankings.
//
// API: GET /market-data/communities/stock-rankings/list (v3)
func (s *Service) ListHotStocks(ctx context.Context) (json.RawMessage, error) {
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/communities/stock-rankings/list", nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// PostsBySymbolRequest holds parameters for ListPostsBySymbol.
type PostsBySymbolRequest struct {
	Symbol        string
	Category      webull.Category
	Keyword       string
	PaginationKey string
}

// ListPostsBySymbol lists community posts for a symbol using cursor pagination.
//
// API: GET /market-data/communities/posts/symbols/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) ListPostsBySymbol(ctx context.Context, req PostsBySymbolRequest) (json.RawMessage, error) {
	if req.Symbol == "" {
		return nil, &webull.ValidationError{Field: "symbol", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	q := map[string]string{"symbol": req.Symbol, "category": string(req.Category)}
	if req.Keyword != "" {
		q["keyword"] = req.Keyword
	}
	webull.ApplyPaginationKey(q, req.PaginationKey)
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/communities/posts/symbols/list", q, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetPost returns a single community post by id.
//
// API: GET /market-data/communities/posts/get (v3)
func (s *Service) GetPost(ctx context.Context, postID string) (json.RawMessage, error) {
	if postID == "" {
		return nil, &webull.ValidationError{Field: "post_id", Message: "required"}
	}
	q := map[string]string{"post_id": postID}
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/communities/posts/get", q, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ListMyPosts lists the current user's community posts using cursor pagination.
//
// API: GET /market-data/communities/my-posts/list (v3)
// Use webull.NextPaginationKey on the returned body to get the next page's cursor.
func (s *Service) ListMyPosts(ctx context.Context, paginationKey string) (json.RawMessage, error) {
	q := map[string]string{}
	webull.ApplyPaginationKey(q, paginationKey)
	var resp json.RawMessage
	if err := s.client.DoGet(ctx, webull.ModuleQuotes, "/market-data/communities/my-posts/list", q, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
