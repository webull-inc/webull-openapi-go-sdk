package webull

import (
	"errors"
	"net/http"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	err := &APIError{
		HTTPStatus: http.StatusBadRequest,
		ErrorCode:  "INVALID_PARAMETER",
		Message:    "Invalid parameter value",
	}

	expected := "webull: http 400, code=INVALID_PARAMETER, message=Invalid parameter value"
	if err.Error() != expected {
		t.Errorf("expected %s, got %s", expected, err.Error())
	}
}

func TestValidationError_Error(t *testing.T) {
	err := &ValidationError{
		Field:   "account_id",
		Message: "required",
	}

	expected := "webull: validation: account_id: required"
	if err.Error() != expected {
		t.Errorf("expected %s, got %s", expected, err.Error())
	}
}

func TestRegionError_Error(t *testing.T) {
	err := &RegionError{
		Method:    "BatchPlaceOrder",
		Region:    RegionHK,
		Supported: []Region{RegionUS},
	}

	expected := "webull: BatchPlaceOrder not supported in region hk (supported: [us])"
	if err.Error() != expected {
		t.Errorf("expected %s, got %s", expected, err.Error())
	}
}

func TestErrors_As(t *testing.T) {
	// Test errors.As for APIError
	apiErr := &APIError{HTTPStatus: 500, ErrorCode: "SERVER_ERROR", Message: "Internal error"}
	var target *APIError
	if !errors.As(apiErr, &target) {
		t.Error("errors.As failed for APIError")
	}
	if target.HTTPStatus != 500 {
		t.Errorf("expected HTTPStatus 500, got %d", target.HTTPStatus)
	}

	// Test errors.As for ValidationError
	validErr := &ValidationError{Field: "test", Message: "invalid"}
	var validTarget *ValidationError
	if !errors.As(validErr, &validTarget) {
		t.Error("errors.As failed for ValidationError")
	}

	// Test errors.As for RegionError
	regionErr := &RegionError{Method: "test", Region: RegionUS}
	var regionTarget *RegionError
	if !errors.As(regionErr, &regionTarget) {
		t.Error("errors.As failed for RegionError")
	}
}

func TestAPIError_IsCategory(t *testing.T) {
	cases := []struct {
		status int
		want   ErrorCode
	}{
		{401, ErrAuthFailed},
		{403, ErrTokenInvalid},
		{429, ErrRateLimited},
		{503, ErrServiceUnavailable},
		{500, ErrServerError},
		{400, ErrInvalidRequest},
	}
	for _, tc := range cases {
		err := &APIError{HTTPStatus: tc.status}
		if !errors.Is(err, tc.want) {
			t.Errorf("status %d: errors.Is(err, %s) = false, want true", tc.status, tc.want)
		}
		// A different category must not match.
		if errors.Is(err, ErrUnknown) && tc.want != ErrUnknown {
			t.Errorf("status %d: unexpectedly matched ErrUnknown", tc.status)
		}
	}
}
