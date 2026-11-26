package events

import (
	"bufio"
	"io"
	"strings"
)

// defaultSSEEventName is used when the server omits the "event" field.
const defaultSSEEventName = "message"

// sseFrame is one decoded Server-Sent Events frame.
type sseFrame struct {
	event string
	data  string
}

// scanSSEFrames reads an SSE byte stream and invokes fn for each complete frame
// until the stream ends or fn returns false (stop) or a read error occurs.
//
// Framing rules (per the SSE spec):
//   - "event:" sets the frame name, "data:" appends a payload line.
//   - multiple "data:" lines in one frame are joined with "\n".
//   - a blank line terminates the current frame.
//   - a line starting with ":" is a comment (e.g. heartbeat) and is skipped.
//   - a single leading space after the field colon is stripped.
func scanSSEFrames(r io.Reader, fn func(sseFrame) bool) error {
	sc := bufio.NewScanner(r)
	// Allow long data lines (order/position payloads can be large).
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var eventName string
	var dataLines []string
	haveFrame := false

	emit := func() bool {
		if !haveFrame {
			return true
		}
		name := eventName
		if name == "" {
			name = defaultSSEEventName
		}
		cont := fn(sseFrame{event: name, data: strings.Join(dataLines, "\n")})
		eventName = ""
		dataLines = dataLines[:0]
		haveFrame = false
		return cont
	}

	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			if !emit() {
				return nil
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			// Comment / heartbeat line.
			continue
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "event":
			eventName = value
			haveFrame = true
		case "data":
			dataLines = append(dataLines, value)
			haveFrame = true
		}
		// Other fields (id, retry) are unused by this channel.
	}
	if err := sc.Err(); err != nil {
		return err
	}
	// Flush a trailing frame not terminated by a blank line.
	emit()
	return nil
}
