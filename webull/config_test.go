package webull

import (
	"context"
	"strings"
	"testing"
)

func TestDefaultEndpoints_AllRegionsHaveHosts(t *testing.T) {
	regions := []Region{
		RegionUS, RegionHK, RegionJP, RegionSG, RegionTH, RegionAU,
		RegionMY, RegionUK, RegionBR, RegionMX, RegionZA, RegionEU,
	}
	modules := []ApiModule{ModuleAPI, ModuleQuotes, ModuleEvents}
	for _, region := range regions {
		cfg := newEndpointConfig(region)
		for _, module := range modules {
			if cfg.Host(module) == "" {
				t.Errorf("region %s module %s: no host configured", region, module)
			}
		}
	}
}

// Built-in endpoints must be public Webull production hosts only; any other
// gateway is configured by the caller with WithEndpoint.
func TestDefaultEndpoints_OnlyPublicHosts(t *testing.T) {
	publicSuffixes := []string{
		".webull.com", ".webull.hk", ".webull.co.jp", ".webull.com.sg",
		".webull.co.th", ".webull.com.au", ".webull.com.my", ".webull-uk.com",
		".webull.eu",
	}
	for key, host := range defaultEndpoints {
		public := false
		for _, suffix := range publicSuffixes {
			if strings.HasSuffix(host, suffix) {
				public = true
				break
			}
		}
		if !public {
			t.Errorf("%v: built-in endpoint %q is not a public Webull host", key, host)
		}
	}
}

// A host set with WithEndpoint replaces the built-in host of that module only.
func TestClient_WithEndpointOverridesBuiltInHost(t *testing.T) {
	const host = "custom-gateway.example.invalid"
	c := NewClient("key", "secret", RegionUS, WithEndpoint(ModuleAPI, host))
	if got := c.Host(ModuleAPI); got != host {
		t.Errorf("Host(ModuleAPI) = %q, want %q", got, host)
	}
	if got, want := c.Host(ModuleQuotes), newEndpointConfig(RegionUS).Host(ModuleQuotes); got != want {
		t.Errorf("Host(ModuleQuotes) = %q, want the built-in %q", got, want)
	}
}

// An unknown region has no built-in hosts: requests fail with a "no endpoint"
// error instead of being sent anywhere.
func TestClient_NoEndpointForUnknownRegion(t *testing.T) {
	c := NewClient("key", "secret", Region("zz"))
	err := c.DoGet(context.Background(), ModuleAPI, "/x", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "no endpoint for module") {
		t.Fatalf("expected a no-endpoint error, got: %v", err)
	}
}
