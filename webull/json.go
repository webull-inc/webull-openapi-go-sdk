package webull

import (
	"bytes"
	"encoding/json"
)

// marshalJSON serializes v to compact JSON without Go's default HTML entity
// escaping, so &, < and > appear as literal characters. The signature digest
// is computed over these exact bytes, so the encoding must be stable.
//
// It uses json.Encoder with SetEscapeHTML(false) rather than a post-hoc byte
// replacement: replacing the \u0026 sequence in the output would also corrupt
// a string value that legitimately contains the literal text "\u0026".
func marshalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	// Encoder.Encode appends a trailing newline; drop it so the bytes match
	// a compact json.Marshal result.
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
