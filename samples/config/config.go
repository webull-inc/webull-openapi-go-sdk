// Package config provides shared configuration for all sample programs.
// It loads settings from the .env file at the project root.
//
// Copy .env.example to .env and fill in your own credentials before running
// samples. The real .env is git-ignored to avoid committing secrets.
package config

import (
	"bufio"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// env holds parsed key-value pairs from .env file.
var env map[string]string

func init() {
	env = loadEnvFile()
}

// NewClient creates a Client from .env configuration.
func NewClient() *webull.Client {
	return NewClientWith(getEnv("optional_api_endpoint"), getEnv("your_app_key"), getEnv("your_app_secret"), getEnv("region_id"))
}

// NewClientWith creates a Client from per-sample credential variables (the
// credential blocks at the top of each sample file). A value that is
// still a placeholder ("<api_endpoint>", "<your_app_key>", ...) or empty is
// ignored and falls back to the value from .env / environment variables.
//
// extra options (for example WithEventsEndpoint / WithQuotesEndpoint) are
// applied after the defaults; nil entries are ignored so the optional-endpoint
// helpers can be passed directly.
func NewClientWith(endpoint, appKey, appSecret, regionID string, extra ...webull.Option) *webull.Client {
	appKey = resolve(appKey, "your_app_key")
	appSecret = resolve(appSecret, "your_app_secret")
	if appKey == "" || appSecret == "" {
		log.Fatal("Please replace your_app_key and your_app_secret (in the sample or in .env) with real credentials.")
	}

	regionID = resolve(regionID, "region_id")
	region := webull.Region(regionID)
	if region == "" {
		region = webull.RegionHK
	}

	var opts []webull.Option

	// Optional: override the API endpoint.
	if endpoint = resolve(endpoint, "optional_api_endpoint"); endpoint != "" {
		opts = append(opts, webull.WithEndpoint(webull.ModuleAPI, endpoint))
	}

	for _, o := range extra {
		if o != nil {
			opts = append(opts, o)
		}
	}

	return webull.NewClient(appKey, appSecret, region, opts...)
}

// WithEventsEndpoint returns a webull.Option overriding the events (gRPC/SSE
// trade-event push) endpoint, distinct from the trading/market-data API
// endpoint set by NewClientWith. endpoint wins when it is a real value;
// otherwise it falls back to optional_events_endpoint or the legacy
// optional_event_api_endpoint from
// .env / environment. Returns nil when neither is set, which is the common
// case in production (the region default applies).
func WithEventsEndpoint(endpoint string) webull.Option {
	if endpoint = resolve(endpoint, "optional_events_endpoint"); endpoint == "" {
		endpoint = getEnv("optional_event_api_endpoint")
		if isPlaceholder(endpoint) {
			endpoint = ""
		}
	}
	if endpoint == "" {
		return nil
	}
	return webull.WithEndpoint(webull.ModuleEvents, endpoint)
}

// WithQuotesEndpoint returns a webull.Option overriding the quotes endpoint
// (webull.ModuleQuotes): market data HTTP queries, instrument lookups and the
// MQTT broker host. It is distinct from the trading API endpoint. endpoint
// wins when it is a real value; otherwise it falls back to the
// optional_quotes_endpoint value from .env / environment. Returns nil when
// neither is set.
func WithQuotesEndpoint(endpoint string) webull.Option {
	if endpoint = resolve(endpoint, "optional_quotes_endpoint"); endpoint == "" {
		return nil
	}
	return webull.WithEndpoint(webull.ModuleQuotes, endpoint)
}

// AccountID returns the account_id from .env or exits if not set.
func AccountID() string {
	return AccountIDWith(getEnv("account_id"))
}

// AccountIDWith resolves the per-sample account_id variable: literal values win;
// placeholders or empty fall back to .env / environment, and a fatal error is
// raised if neither is set.
func AccountIDWith(accountID string) string {
	id := resolve(accountID, "account_id")
	if id == "" {
		log.Fatal("Please replace account_id (in the sample or in .env) with your real account ID.")
	}
	return id
}

// resolve returns the per-sample value when it is a real value, otherwise
// falls back to the value of key from .env / OS environment (where its own
// placeholder markers are treated as unset as well).
func resolve(v, key string) string {
	if v != "" && !isPlaceholder(v) {
		return v
	}
	return unplaceholder(getEnv(key), key)
}

// isPlaceholder reports whether v looks like "<api_endpoint>" style marker.
func isPlaceholder(v string) bool {
	return strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">")
}

// unplaceholder returns "" for placeholder-looking values ("<api_endpoint>")
// so callers can distinguish "unset" from a real value.
func unplaceholder(v, key string) string {
	if v == "" || isPlaceholder(v) || (key != "" && v == "<"+key+">") {
		return ""
	}
	return v
}

// Get returns any other configured value by key (empty if not set), e.g.
// MQTT streaming credentials.
func Get(key string) string {
	return unplaceholder(getEnv(key), key)
}

// getEnv looks up a key from the parsed .env map, falling back to OS env.
func getEnv(key string) string {
	if v, ok := env[key]; ok {
		return v
	}
	return os.Getenv(key)
}

// loadEnvFile reads the .env file from the project root and returns key-value pairs.
func loadEnvFile() map[string]string {
	result := make(map[string]string)

	envPath := findEnvFile()
	if envPath == "" {
		return result
	}

	f, err := os.Open(envPath) // #nosec G304 -- path comes from the sample's own .env lookup
	if err != nil {
		return result
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Parse key = value (with optional quotes)
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		// Strip a trailing inline comment (everything after " #").
		if i := strings.Index(value, " #"); i >= 0 {
			value = strings.TrimSpace(value[:i])
		}
		// Remove surrounding quotes
		value = strings.Trim(value, `"'`)
		// A duplicate key later in the file never overrides an earlier value,
		// so trailing alternate-market examples cannot hijack the samples.
		if _, exists := result[key]; exists {
			continue
		}
		result[key] = value
	}
	return result
}

// findEnvFile walks up from the current source file to find .env at project root.
func findEnvFile() string {
	// Try relative to this source file (works when running from any directory)
	_, filename, _, ok := runtime.Caller(0)
	if ok {
		// This file is at samples/config/config.go, project root is two levels up.
		dir := filepath.Dir(filepath.Dir(filepath.Dir(filename)))
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// Fallback: try current working directory
	if path, err := filepath.Abs(".env"); err == nil {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return ""
}
