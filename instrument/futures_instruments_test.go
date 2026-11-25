package instrument

import (
	"encoding/json"
	"testing"
)

// Size must keep the exact decimal text and accept a number or a numeric
// string; Unit is the API's unit enum name.
func TestFuturesInstrument_DecodesSizeAndUnit(t *testing.T) {
	for _, body := range []string{
		`{"size":50.0,"unit":"INDEX_POINTS"}`,
		`{"size":"50.0","unit":"INDEX_POINTS"}`,
	} {
		var fi FuturesInstrument
		if err := json.Unmarshal([]byte(body), &fi); err != nil {
			t.Fatalf("Unmarshal(%s): %v", body, err)
		}
		if fi.Size.String() != "50.0" || fi.Unit != "INDEX_POINTS" {
			t.Errorf("decoded %s as size=%q unit=%q", body, fi.Size, fi.Unit)
		}
	}
}
