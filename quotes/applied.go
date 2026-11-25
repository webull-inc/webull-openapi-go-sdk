package quotes

import (
	"errors"
	"fmt"
)

// ErrNotApplied is returned (wrapped) when a write endpoint answers HTTP 200
// with the boolean result false, meaning the server did not apply the change.
// Test for it with errors.Is(err, quotes.ErrNotApplied).
var ErrNotApplied = errors.New("quotes: operation not applied")

// checkApplied turns an explicit false result into ErrNotApplied. A missing or
// null body is treated as success, as the request itself succeeded.
func checkApplied(path string, result *bool) error {
	if result != nil && !*result {
		return fmt.Errorf("%w: %s returned false", ErrNotApplied, path)
	}
	return nil
}
