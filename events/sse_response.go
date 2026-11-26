package events

import "encoding/json"

// Control event-type values, kept identical to the gRPC EventType enum so that
// handlers written against either channel behave the same. Declared locally so
// the SSE channel does not depend on protobuf.
const (
	sseEventTypeSubscribeSuccess = 0
	sseEventTypePing             = 1
	sseEventTypeAuthError        = 2
	sseEventTypeNumOfConnExceed  = 3
	sseEventTypeSubscribeExpired = 4
)

// SSE frame names pushed by the server.
const (
	sseFrameSubscribeSuccess = "subscribeSuccess"
	sseFramePing             = "ping"
	sseFrameBusiness         = "event"
	sseFrameAuthError        = "authError"
	sseFrameNumOfConnExceed  = "numOfConnExceed"
	sseFrameSubscribeExpired = "subscribeExpired"
)

// frameNameToEventType maps a frame name to its event-type value, used when a
// frame omits the eventType field.
var frameNameToEventType = map[string]int{
	sseFrameSubscribeSuccess: sseEventTypeSubscribeSuccess,
	sseFramePing:             sseEventTypePing,
	sseFrameAuthError:        sseEventTypeAuthError,
	sseFrameNumOfConnExceed:  sseEventTypeNumOfConnExceed,
	sseFrameSubscribeExpired: sseEventTypeSubscribeExpired,
}

// SseSubscribeResponse is a decoded SSE frame. Its fields intentionally match
// the gRPC SubscribeResponse (EventType/SubscribeType/ContentType/Payload/
// RequestID/Timestamp) so callbacks are transport-agnostic.
type SseSubscribeResponse struct {
	// Event is the raw SSE frame name (e.g. "subscribeSuccess", "event").
	Event string `json:"-"`
	// RawData is the undecoded JSON payload of the frame's data field.
	RawData string `json:"-"`

	EventType     int         `json:"eventType"`
	SubscribeType int         `json:"subscribeType"`
	ContentType   string      `json:"contentType"`
	Payload       string      `json:"payload"`
	RequestID     string      `json:"requestId"`
	Timestamp     json.Number `json:"timestamp"`
}

// parseSseResponse decodes an SSE frame into an SseSubscribeResponse. When the
// frame data omits eventType, it is inferred from the frame name.
func parseSseResponse(frame sseFrame) (*SseSubscribeResponse, error) {
	resp := &SseSubscribeResponse{Event: frame.event, RawData: frame.data}
	if frame.data == "" {
		if et, ok := frameNameToEventType[frame.event]; ok {
			resp.EventType = et
		}
		return resp, nil
	}
	// eventType may be absent; distinguish "absent" from a real 0 by decoding
	// into a presence-aware probe first.
	var probe struct {
		EventType *int `json:"eventType"`
	}
	if err := json.Unmarshal([]byte(frame.data), &probe); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(frame.data), resp); err != nil {
		return nil, err
	}
	if probe.EventType == nil {
		if et, ok := frameNameToEventType[frame.event]; ok {
			resp.EventType = et
		}
	}
	return resp, nil
}
