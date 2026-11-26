package config

import (
	"encoding/json"
	"fmt"
)

// Dump prints a labeled, indented JSON view of any API response value.
//
// It uses the standard library marshaler, so response structs' `omitempty`
// tags take effect: only fields the server actually returned are shown. This
// matches the convention used by mainstream Go SDK examples. To see the full
// field set a type defines, refer to its struct definition / godoc.
func Dump(label string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Printf("%s: <marshal error: %v>\n", label, err)
		return
	}
	fmt.Printf("%s:\n%s\n", label, string(b))
}
