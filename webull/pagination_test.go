package webull

import "testing"

func TestNextPaginationKey(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"snake_case", `{"data":[],"pagination_key":"c1"}`, "c1"},
		{"camelCase", `{"data":[],"paginationKey":"c2"}`, "c2"},
		{"snake preferred over camel", `{"pagination_key":"c1","paginationKey":"c2"}`, "c1"},
		{"last page empty", `{"data":[]}`, ""},
		{"not an object", `[1,2,3]`, ""},
		{"invalid json", `not json`, ""},
		{"empty", ``, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextPaginationKey([]byte(tt.body)); got != tt.want {
				t.Errorf("NextPaginationKey(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}
