package config

import (
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// useEnv replaces the parsed .env contents for one test so the result never
// depends on a developer's local .env or OS environment.
func useEnv(t *testing.T, values map[string]string) {
	t.Helper()
	prev := env
	env = values
	t.Cleanup(func() { env = prev })
	// getEnv falls back to the OS environment; clear the keys we read.
	for _, k := range []string{"optional_events_endpoint", "optional_event_api_endpoint", "optional_quotes_endpoint", "optional_api_endpoint"} {
		t.Setenv(k, "")
	}
}

func TestWithEventsEndpoint(t *testing.T) {
	useEnv(t, map[string]string{})

	if WithEventsEndpoint("<event_api_endpoint>") != nil || WithEventsEndpoint("") != nil {
		t.Error("a placeholder or empty value with nothing in .env must yield no option")
	}
	opt := WithEventsEndpoint("events.example.test")
	if opt == nil {
		t.Fatal("a real value must yield an option")
	}
	c := webull.NewClient("k", "s", webull.RegionUS, opt)
	if got := c.Host(webull.ModuleEvents); got != "events.example.test" {
		t.Errorf("events host = %q, want events.example.test", got)
	}
}

func TestWithEventsEndpoint_FallsBackToEnv(t *testing.T) {
	useEnv(t, map[string]string{"optional_events_endpoint": "events.env.test"})

	opt := WithEventsEndpoint("<event_api_endpoint>")
	if opt == nil {
		t.Fatal("a placeholder must fall back to optional_events_endpoint from .env")
	}
	c := webull.NewClient("k", "s", webull.RegionUS, opt)
	if got := c.Host(webull.ModuleEvents); got != "events.env.test" {
		t.Errorf("events host = %q, want events.env.test", got)
	}
	// A literal value in the sample wins over .env.
	c2 := webull.NewClient("k", "s", webull.RegionUS, WithEventsEndpoint("events.literal.test"))
	if got := c2.Host(webull.ModuleEvents); got != "events.literal.test" {
		t.Errorf("events host = %q, want the literal to win over .env", got)
	}
	// The legacy key optional_event_api_endpoint is still honoured.
	useEnv(t, map[string]string{"optional_event_api_endpoint": "events.legacy.test"})
	if WithEventsEndpoint("<event_api_endpoint>") == nil {
		t.Fatal("the legacy optional_event_api_endpoint key must still work")
	}
}

func TestWithQuotesEndpoint(t *testing.T) {
	useEnv(t, map[string]string{})

	if WithQuotesEndpoint("<quotes_endpoint>") != nil {
		t.Error("a placeholder with nothing in .env must yield no option")
	}
	opt := WithQuotesEndpoint("quotes.example.test")
	if opt == nil {
		t.Fatal("a real value must yield an option")
	}
	c := webull.NewClient("k", "s", webull.RegionUS, opt)
	if got := c.Host(webull.ModuleQuotes); got != "quotes.example.test" {
		t.Errorf("quotes host = %q, want quotes.example.test", got)
	}
}

func TestWithQuotesEndpoint_FallsBackToEnv(t *testing.T) {
	useEnv(t, map[string]string{"optional_quotes_endpoint": "quotes.env.test"})

	opt := WithQuotesEndpoint("<quotes_endpoint>")
	if opt == nil {
		t.Fatal("a placeholder must fall back to optional_quotes_endpoint from .env")
	}
	c := webull.NewClient("k", "s", webull.RegionUS, opt)
	if got := c.Host(webull.ModuleQuotes); got != "quotes.env.test" {
		t.Errorf("quotes host = %q, want quotes.env.test", got)
	}
}

// NewClientWith must tolerate the nil options the helpers return (webull
// would panic on a nil Option) and keep the three endpoints independent.
func TestNewClientWith_NilAndIndependentEndpoints(t *testing.T) {
	useEnv(t, map[string]string{})

	c := NewClientWith("api.example.test", "key", "secret", "us",
		WithEventsEndpoint("<event_api_endpoint>"), // nil
		WithQuotesEndpoint("quotes.example.test"),
	)
	if got := c.Host(webull.ModuleAPI); got != "api.example.test" {
		t.Errorf("API host = %q", got)
	}
	if got := c.Host(webull.ModuleQuotes); got != "quotes.example.test" {
		t.Errorf("quotes host = %q", got)
	}
	def := webull.NewClient("k", "s", webull.RegionUS).Host(webull.ModuleEvents)
	if got := c.Host(webull.ModuleEvents); got != def {
		t.Errorf("events host = %q, want region default %q", got, def)
	}
}
