package quotes

import (
	"fmt"
	"strings"
	"time"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// AI-Assisted

const economicCalendarMaxDays = 365

const dateLayout = "2006-01-02"

func parseOptionalDate(field, value string) (time.Time, bool, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return time.Time{}, false, nil
	}
	t, err := time.Parse(dateLayout, v)
	if err != nil {
		return time.Time{}, false, &webull.ValidationError{Field: field, Message: "must be in yyyy-MM-dd format"}
	}
	return t, true, nil
}

// validateDateRange checks optional yyyy-MM-dd dates: format, start <= end when both are
// given, and span <= maxDays when maxDays > 0.
func validateDateRange(start, end string, maxDays int) error {
	s, okS, err := parseOptionalDate("start_date", start)
	if err != nil {
		return err
	}
	e, okE, err := parseOptionalDate("end_date", end)
	if err != nil {
		return err
	}
	if !okS || !okE {
		return nil
	}
	if s.After(e) {
		return &webull.ValidationError{Field: "start_date", Message: "must not be later than end_date"}
	}
	if maxDays > 0 && int(e.Sub(s).Hours()/24) > maxDays {
		return &webull.ValidationError{Field: "start_date", Message: fmt.Sprintf("date range between start_date and end_date must not exceed %d days", maxDays)}
	}
	return nil
}

func validateCik(cik string) error {
	if strings.TrimSpace(cik) == "" {
		return &webull.ValidationError{Field: "cik", Message: "required"}
	}
	return nil
}

// validateUnusualCount: Count 0 means "not set"; otherwise it must be within 1~30.
func validateUnusualCount(count int) error {
	if count < 0 || count > 30 {
		return &webull.ValidationError{Field: "count", Message: "must be between 1 and 30"}
	}
	return nil
}
