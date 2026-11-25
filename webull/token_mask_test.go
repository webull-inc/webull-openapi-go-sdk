package webull

import (
	"strings"
	"testing"
)

func TestMaskToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  string
	}{
		{"empty", "", "******"},
		{"shorter than 6", "abc", "******"},
		{"exactly 6", "abcdef", "******"},
		{"7 chars", "abcdefg", "abcdef***"},
		{"long token", "0123456789abcdefghijklmnopqrstuv", "012345***"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maskToken(tt.token); got != tt.want {
				t.Errorf("maskToken(%q) = %q, want %q", tt.token, got, tt.want)
			}
		})
	}
}

// The tail of the token must never appear in the masked value.
func TestMaskToken_NeverRevealsTail(t *testing.T) {
	token := "AAAAAA-middle-part-ZZZZ"
	if got := maskToken(token); strings.Contains(got, "ZZZZ") || strings.Contains(got, "middle") {
		t.Errorf("maskToken(%q) = %q leaks more than the first 6 characters", token, got)
	}
}
