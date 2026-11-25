package webull

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type recordingLogger struct{ warns int }

func (r *recordingLogger) Debug(string, ...any) {}
func (r *recordingLogger) Info(string, ...any)  {}
func (r *recordingLogger) Warn(string, ...any)  { r.warns++ }
func (r *recordingLogger) Error(string, ...any) {}
func (r *recordingLogger) IsDebugEnabled() bool { return false }

func TestNamedLogger_FollowsClientLogger(t *testing.T) {
	custom := &recordingLogger{}
	c := NewClient("k", "s", RegionUS, WithLogger(custom))

	c.NamedLogger("token-manager").Warn("hello")
	if custom.warns != 1 {
		t.Errorf("custom logger warns = %d, want 1: components must log through WithLogger", custom.warns)
	}
}

func TestNamedLogger_DefaultsToNamedLogger(t *testing.T) {
	c := NewClient("k", "s", RegionUS)
	if got, want := c.NamedLogger("grpc-events"), GetLogger("grpc-events"); got != want {
		t.Error("without WithLogger, NamedLogger must return the default named logger")
	}
}

func TestNamedLogger_WithLogLevel(t *testing.T) {
	c := NewClient("k", "s", RegionUS, WithLogLevel(LogLevelDebug))
	if c.NamedLogger("x") != c.logger {
		t.Error("WithLogLevel must also be honored by components")
	}
}

func TestBuildTransport_HonorsProxyEnvironmentByDefault(t *testing.T) {
	tr := DefaultRuntimeOptions().BuildTransport()
	if tr.Proxy == nil {
		t.Fatal("Transport.Proxy is nil: HTTP_PROXY/HTTPS_PROXY would be ignored")
	}
	if tr.TLSClientConfig == nil || tr.TLSClientConfig.MinVersion == 0 {
		t.Error("a minimum TLS version must be enforced")
	}
}

func TestBuildTransport_ExplicitProxyWins(t *testing.T) {
	opts := DefaultRuntimeOptions().WithProxy(ProxyHTTP, "proxy.example.com:8080")
	tr := opts.BuildTransport()
	req := httptest.NewRequest(http.MethodGet, "https://api.webull.com/x", nil)
	u, err := tr.Proxy(req)
	if err != nil || u == nil || u.Host != "proxy.example.com:8080" {
		t.Errorf("proxy = %v, %v, want proxy.example.com:8080", u, err)
	}
}

func TestRedactProxyAddress(t *testing.T) {
	tests := map[string]string{
		"proxy.example.com:8080":                "proxy.example.com:8080",
		"user:secret@proxy.example.com:8080":    "***@proxy.example.com:8080",
		"user:p@ss@word@proxy.example.com:1080": "***@proxy.example.com:1080",
	}
	for in, want := range tests {
		if got := redactProxyAddress(in); got != want {
			t.Errorf("redactProxyAddress(%q) = %q, want %q", in, got, want)
		}
	}
}
