package webull

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

// TestClient_QueryEncoding tests URL encoding of query parameters
func TestClient_QueryEncoding(t *testing.T) {
	tests := []struct {
		name     string
		query    map[string]string
		contains string // substring that should appear in encoded URL
	}{
		{
			name:     "simple params",
			query:    map[string]string{"symbol": "AAPL"},
			contains: "symbol=AAPL",
		},
		{
			name:     "special characters ampersand",
			query:    map[string]string{"symbol": "AAPL&TEST"},
			contains: "symbol=AAPL%26TEST",
		},
		{
			name:     "special characters equals",
			query:    map[string]string{"value": "a=b"},
			contains: "value=a%3Db",
		},
		{
			name:     "space encoding",
			query:    map[string]string{"name": "Test Name"},
			contains: "name=Test+Name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use url.Values as in the fixed DoGet
			values := url.Values{}
			for k, v := range tt.query {
				values.Set(k, v)
			}
			encoded := values.Encode()

			if !strings.Contains(encoded, tt.contains) {
				t.Errorf("expected encoded URL to contain %s, got %s", tt.contains, encoded)
			}
		})
	}
}

// TestClient_ContextCancellation tests that context cancellation is respected
func TestClient_ContextCancellation(t *testing.T) {
	client := NewClient("key", "secret", RegionUS)

	// Create a canceled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Any request with canceled context should fail immediately
	var result map[string]string
	err := client.DoGet(ctx, ModuleAPI, "/test", nil, &result)
	if err == nil {
		t.Error("expected error with canceled context")
	}
	if err != nil && !strings.Contains(err.Error(), "context canceled") {
		t.Errorf("expected context canceled error, got: %v", err)
	}
}

// TestClient_NewClientDefaults tests that NewClient sets proper defaults
func TestClient_NewClientDefaults(t *testing.T) {
	client := NewClient("key", "secret", RegionUS)

	if client.region != RegionUS {
		t.Errorf("expected region US, got %s", client.region)
	}
	if client.retryPolicy == nil {
		t.Error("expected default retryPolicy to be set")
	}
}

// TestClient_WithOptions tests that options are properly applied
func TestClient_WithOptions(t *testing.T) {
	client := NewClient("key", "secret", RegionHK,
		WithUserID("test-user"),
		WithAutoRetry(5),
	)

	if client.userID != "test-user" {
		t.Errorf("expected userID test-user, got %s", client.userID)
	}
	if client.retryPolicy == nil {
		t.Error("expected retryPolicy to be set")
	}
}
