package events

import (
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// The events (gRPC/SSE) host is a separate endpoint from the trading API
// host: overriding one must not change the other.
func TestEventsHost_IndependentOfAPIEndpoint(t *testing.T) {
	c := webull.NewClient("k", "s", webull.RegionUS,
		webull.WithEndpoint(webull.ModuleAPI, "api.example.test"),
		webull.WithEndpoint(webull.ModuleEvents, "events.example.test"),
	)

	g, err := NewGRPCClient(c)
	if err != nil {
		t.Fatalf("NewGRPCClient: %v", err)
	}
	t.Cleanup(func() { _ = g.Close() })
	if g.host != "events.example.test" {
		t.Errorf("gRPC host = %q, want events.example.test", g.host)
	}

	s, err := NewSSEClient(c)
	if err != nil {
		t.Fatalf("NewSSEClient: %v", err)
	}
	if s.host != "events.example.test" {
		t.Errorf("SSE host = %q, want events.example.test", s.host)
	}

	if got := c.Host(webull.ModuleAPI); got != "api.example.test" {
		t.Errorf("API host = %q, want it untouched by the events override", got)
	}
}

// Overriding only the API endpoint must leave the events host at the region
// default; the two were previously conflated in the samples.
func TestEventsHost_APIOverrideDoesNotLeak(t *testing.T) {
	def := webull.NewClient("k", "s", webull.RegionUS).Host(webull.ModuleEvents)
	c := webull.NewClient("k", "s", webull.RegionUS,
		webull.WithEndpoint(webull.ModuleAPI, "api.example.test"))

	if got := c.Host(webull.ModuleEvents); got != def {
		t.Errorf("events host = %q, want the region default %q", got, def)
	}
	s, err := NewSSEClient(c)
	if err != nil {
		t.Fatalf("NewSSEClient: %v", err)
	}
	if s.host != def {
		t.Errorf("SSE host = %q, want the region default %q", s.host, def)
	}
}
