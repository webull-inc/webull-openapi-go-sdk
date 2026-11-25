package webull

// Region identifies a Webull deployment region.
type Region string

const (
	RegionUS Region = "us"
	RegionHK Region = "hk"
	RegionJP Region = "jp"
	RegionSG Region = "sg"
	RegionTH Region = "th"
	RegionAU Region = "au"
	RegionMY Region = "my"
	RegionUK Region = "uk"
	RegionBR Region = "br"
	RegionMX Region = "mx"
	RegionZA Region = "za"
	RegionEU Region = "eu"
)

// ApiModule identifies an API service type. Each module has its own host,
// which can be overridden with WithEndpoint.
type ApiModule string

const (
	// ModuleAPI is the trading API: authentication and 2FA tokens, accounts,
	// assets, orders, activities, /trade/* (trade calendar, trade instrument)
	// and the streaming subscribe/unsubscribe calls.
	ModuleAPI ApiModule = "api"
	// ModuleQuotes is the market data API: the HTTP queries of package quotes
	// (/market-data/* and /instrument/corp-action), instrument lookups under
	// /trading/instruments/* (package instrument) and the MQTT broker (package
	// streaming). The streaming subscribe/unsubscribe calls use ModuleAPI.
	ModuleQuotes ApiModule = "quotes"
	// ModuleEvents is the trade-event push gateway (gRPC and SSE, package events).
	ModuleEvents ApiModule = "events"
)

// endpointKey uniquely identifies an endpoint by region and module.
type endpointKey struct {
	region Region
	module ApiModule
}

// defaultEndpoints maps (region, module) to the built-in production host.
var defaultEndpoints = map[endpointKey]string{
	// US PRD
	{RegionUS, ModuleAPI}:    "api.webull.com",
	{RegionUS, ModuleQuotes}: "data-api.webull.com",
	{RegionUS, ModuleEvents}: "events-api.webull.com",
	// HK PRD
	{RegionHK, ModuleAPI}:    "api.webull.hk",
	{RegionHK, ModuleQuotes}: "data-api.webull.hk",
	{RegionHK, ModuleEvents}: "events-api.webull.hk",

	// JP PRD
	{RegionJP, ModuleAPI}:    "api.webull.co.jp",
	{RegionJP, ModuleQuotes}: "data-api.webull.co.jp",
	{RegionJP, ModuleEvents}: "events-api.webull.co.jp",

	// SG PRD
	{RegionSG, ModuleAPI}:    "api.webull.com.sg",
	{RegionSG, ModuleQuotes}: "data-api.webull.com.sg",
	{RegionSG, ModuleEvents}: "events-api.webull.com.sg",

	// TH PRD
	{RegionTH, ModuleAPI}:    "api.webull.co.th",
	{RegionTH, ModuleQuotes}: "data-api.webull.co.th",
	{RegionTH, ModuleEvents}: "events-api.webull.co.th",

	// AU PRD
	{RegionAU, ModuleAPI}:    "api.webull.com.au",
	{RegionAU, ModuleQuotes}: "data-api.webull.com.au",
	{RegionAU, ModuleEvents}: "events-api.webull.com.au",

	// MY PRD
	{RegionMY, ModuleAPI}:    "api.webull.com.my",
	{RegionMY, ModuleQuotes}: "data-api.webull.com.my",
	{RegionMY, ModuleEvents}: "events-api.webull.com.my",
	// UK PRD
	{RegionUK, ModuleAPI}:    "api.webull-uk.com",
	{RegionUK, ModuleQuotes}: "data-api.webull-uk.com",
	{RegionUK, ModuleEvents}: "events-api.webull-uk.com",
	// EU PRD
	{RegionEU, ModuleAPI}:    "api.webull.eu",
	{RegionEU, ModuleQuotes}: "data-api.webull.eu",
	{RegionEU, ModuleEvents}: "events-api.webull.eu",
	// BR / MX PRD share the US endpoints.
	{RegionBR, ModuleAPI}:    "api.webull.com",
	{RegionBR, ModuleQuotes}: "data-api.webull.com",
	{RegionBR, ModuleEvents}: "events-api.webull.com",
	{RegionMX, ModuleAPI}:    "api.webull.com",
	{RegionMX, ModuleQuotes}: "data-api.webull.com",
	{RegionMX, ModuleEvents}: "events-api.webull.com",
	// ZA PRD shares the AU endpoints.
	{RegionZA, ModuleAPI}:    "api.webull.com.au",
	{RegionZA, ModuleQuotes}: "data-api.webull.com.au",
	{RegionZA, ModuleEvents}: "events-api.webull.com.au",
}

// EndpointConfig resolves API hosts for a given region. Hosts set with
// WithEndpoint take precedence over the built-in production defaults.
type EndpointConfig struct {
	region    Region
	overrides map[ApiModule]string
}

// newEndpointConfig creates an EndpointConfig for the given region.
func newEndpointConfig(region Region) *EndpointConfig {
	return &EndpointConfig{
		region:    region,
		overrides: make(map[ApiModule]string),
	}
}

// setOverride registers a custom host for the given module.
func (e *EndpointConfig) setOverride(module ApiModule, host string) {
	e.overrides[module] = host
}

// Host returns the host for the given API module.
// It checks user overrides first, then falls back to the built-in default.
// Returns an empty string if no mapping exists.
func (e *EndpointConfig) Host(module ApiModule) string {
	if host, ok := e.overrides[module]; ok {
		return host
	}
	return defaultEndpoints[endpointKey{e.region, module}]
}
