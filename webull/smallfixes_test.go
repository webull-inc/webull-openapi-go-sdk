package webull

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestBuildUserAgent_NoDuplicateArch(t *testing.T) {
	ua := buildUserAgent()
	if !strings.HasPrefix(ua, sdkName+"/"+Version) {
		t.Errorf("user agent = %q, want it to start with %s/%s", ua, sdkName, Version)
	}
	// The architecture must appear exactly once (it was duplicated before).
	if n := strings.Count(ua, ";"); n != 1 {
		t.Errorf("user agent = %q, want a single ';' separator", ua)
	}
}

func TestMarshalJSON_DoesNotEscapeHTML(t *testing.T) {
	b, err := marshalJSON(map[string]string{"q": "a&b<c>d"})
	if err != nil {
		t.Fatalf("marshalJSON: %v", err)
	}
	if !bytes.Contains(b, []byte(`a&b<c>d`)) {
		t.Errorf("marshalJSON = %s, want literal &, <, >", b)
	}
	if bytes.Contains(b, []byte(`\u0026`)) {
		t.Errorf("marshalJSON = %s, must not emit \\u0026", b)
	}
	if bytes.HasSuffix(b, []byte("\n")) {
		t.Errorf("marshalJSON = %q, must not have a trailing newline", b)
	}
}

// A string value containing the literal text \u0026 must survive intact; the
// old byte-replacement implementation corrupted it.
func TestMarshalJSON_PreservesLiteralEscapeText(t *testing.T) {
	b, err := marshalJSON(map[string]string{"raw": `\u0026`})
	if err != nil {
		t.Fatalf("marshalJSON: %v", err)
	}
	var round map[string]string
	if err := json.Unmarshal(b, &round); err != nil {
		t.Fatalf("output is not valid JSON (%s): %v", b, err)
	}
	if round["raw"] != `\u0026` {
		t.Errorf("round-tripped value = %q, want %q", round["raw"], `\u0026`)
	}
}

func TestRegionError_Is(t *testing.T) {
	err := &RegionError{Method: "X", Region: RegionUS, Supported: []Region{RegionJP}}
	if !errors.Is(err, ErrRegionNotSupported) {
		t.Error("errors.Is(RegionError, ErrRegionNotSupported) = false, want true")
	}
	if errors.Is(err, ErrRateLimited) {
		t.Error("RegionError must not match ErrRateLimited")
	}
}

func TestValidationError_Is(t *testing.T) {
	required := &ValidationError{Field: "symbol", Message: "required"}
	if !errors.Is(required, ErrMissingParameter) {
		t.Error("required ValidationError should match ErrMissingParameter")
	}
	if !errors.Is(required, ErrInvalidParameter) {
		t.Error("required ValidationError should also match ErrInvalidParameter")
	}
	invalid := &ValidationError{Field: "count", Message: "must be positive"}
	if errors.Is(invalid, ErrMissingParameter) {
		t.Error("non-required ValidationError must not match ErrMissingParameter")
	}
	if !errors.Is(invalid, ErrInvalidParameter) {
		t.Error("non-required ValidationError should match ErrInvalidParameter")
	}
}

func TestAPIError_Is(t *testing.T) {
	e := &APIError{HTTPStatus: 429}
	if !errors.Is(e, ErrRateLimited) {
		t.Error("429 APIError should match ErrRateLimited")
	}
	if errors.Is(e, ErrServerError) {
		t.Error("429 APIError must not match ErrServerError")
	}
}
