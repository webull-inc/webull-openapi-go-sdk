package webull

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ProxyType defines the proxy type.
type ProxyType string

const (
	ProxyHTTP   ProxyType = "http"
	ProxySOCKS5 ProxyType = "socks5"
)

// RuntimeOptions provides fine-grained control over the HTTP client: timeouts,
// connection pool, TLS and proxy. Apply it to a Client with WithRuntimeOptions.
// An option that is not set falls back to the parent (see WithParent) and then
// to the built-in default.
//
// Retries are configured separately, with WithAutoRetry or WithRetryPolicy on
// the Client.
type RuntimeOptions struct {
	parent *RuntimeOptions

	// HTTP timeout settings
	connectTimeout  *time.Duration
	readTimeout     *time.Duration
	idleConnTimeout *time.Duration
	maxIdleConns    *int
	maxConnsPerHost *int

	// SSL/TLS settings
	ignoreSSL  *bool
	customCAs  []*x509.Certificate
	clientCert *tls.Certificate
	serverName *string

	// Proxy settings
	proxyType    *ProxyType
	proxyAddress *string
}

// RuntimeOption configures RuntimeOptions parameters.
type RuntimeOption func(*RuntimeOptions)

// NewRuntimeOptions creates an empty RuntimeOptions. Every value that is not
// set explicitly resolves to its built-in default when it is read.
func NewRuntimeOptions(opts ...RuntimeOption) *RuntimeOptions {
	r := &RuntimeOptions{}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// DefaultRuntimeOptions returns the default runtime options: 5s connect
// timeout, 10s read timeout, 30s idle connection timeout, at most 5 idle
// connections and 10 connections per host.
func DefaultRuntimeOptions() *RuntimeOptions {
	connect := 5 * time.Second
	read := 10 * time.Second
	idle := 30 * time.Second
	maxIdle := 5
	maxConns := 10

	return &RuntimeOptions{
		connectTimeout:  &connect,
		readTimeout:     &read,
		idleConnTimeout: &idle,
		maxIdleConns:    &maxIdle,
		maxConnsPerHost: &maxConns,
	}
}

// WithParent sets the parent RuntimeOptions for inheritance. Every option that
// is not set on r, including the TLS server name, custom CAs and client
// certificate, is taken from the nearest configuration in the parent chain that
// sets it. An option set on r replaces the inherited value; in particular,
// custom CAs set on r replace the parent's rather than extending them.
func (r *RuntimeOptions) WithParent(parent *RuntimeOptions) *RuntimeOptions {
	r.parent = parent
	return r
}

// WithConnectTimeout sets the timeout for establishing a connection. It is
// applied to both the TCP dial and the TLS handshake.
func (r *RuntimeOptions) WithConnectTimeout(d time.Duration) *RuntimeOptions {
	r.connectTimeout = &d
	return r
}

// WithReadTimeout sets the timeout for a whole request, from sending it until
// the response body has been read (http.Client.Timeout). It is also used as
// the timeout for receiving the response headers.
func (r *RuntimeOptions) WithReadTimeout(d time.Duration) *RuntimeOptions {
	r.readTimeout = &d
	return r
}

// WithIdleConnTimeout sets the idle connection timeout.
func (r *RuntimeOptions) WithIdleConnTimeout(d time.Duration) *RuntimeOptions {
	r.idleConnTimeout = &d
	return r
}

// WithMaxIdleConns sets the maximum number of idle connections.
func (r *RuntimeOptions) WithMaxIdleConns(n int) *RuntimeOptions {
	r.maxIdleConns = &n
	return r
}

// WithMaxConnsPerHost sets the maximum number of connections per host.
func (r *RuntimeOptions) WithMaxConnsPerHost(n int) *RuntimeOptions {
	r.maxConnsPerHost = &n
	return r
}

// WithIgnoreSSL disables TLS certificate and hostname verification for the
// HTTP API and SSE clients. It defaults to false and is intended only for
// local testing against gateways with self-signed certificates.
//
// WARNING: never enable it in production. It removes protection against
// man-in-the-middle attacks on requests that carry your signature and 2FA
// token. To trust a private or self-signed CA, use WithCustomCAs instead,
// which keeps verification on. A warning is logged whenever it is enabled.
// The client certificate (WithClientCert) and the SNI server name
// (WithServerName) are still applied; custom CAs are not used.
func (r *RuntimeOptions) WithIgnoreSSL(ignore bool) *RuntimeOptions {
	r.ignoreSSL = &ignore
	return r
}

// WithServerName sets the server name for TLS certificate verification.
func (r *RuntimeOptions) WithServerName(name string) *RuntimeOptions {
	r.serverName = &name
	return r
}

// WithCustomCAs sets the root CA certificates used to verify the server. When
// at least one is given, they replace the system root CAs, so include every CA
// the server certificate chain needs. Calling it more than once accumulates
// the certificates.
func (r *RuntimeOptions) WithCustomCAs(certs ...*x509.Certificate) *RuntimeOptions {
	r.customCAs = append(r.customCAs, certs...)
	return r
}

// WithClientCert sets a client certificate for mutual TLS authentication.
func (r *RuntimeOptions) WithClientCert(cert tls.Certificate) *RuntimeOptions {
	r.clientCert = &cert
	return r
}

// WithProxy sets the proxy configuration.
func (r *RuntimeOptions) WithProxy(proxyType ProxyType, address string) *RuntimeOptions {
	r.proxyType = &proxyType
	r.proxyAddress = &address
	return r
}

// Getters with parent fallback

func (r *RuntimeOptions) ConnectTimeout() time.Duration {
	if r.connectTimeout != nil {
		return *r.connectTimeout
	}
	if r.parent != nil {
		return r.parent.ConnectTimeout()
	}
	return 5 * time.Second
}

func (r *RuntimeOptions) ReadTimeout() time.Duration {
	if r.readTimeout != nil {
		return *r.readTimeout
	}
	if r.parent != nil {
		return r.parent.ReadTimeout()
	}
	return 10 * time.Second
}

func (r *RuntimeOptions) IdleConnTimeout() time.Duration {
	if r.idleConnTimeout != nil {
		return *r.idleConnTimeout
	}
	if r.parent != nil {
		return r.parent.IdleConnTimeout()
	}
	return 30 * time.Second
}

func (r *RuntimeOptions) MaxIdleConns() int {
	if r.maxIdleConns != nil {
		return *r.maxIdleConns
	}
	if r.parent != nil {
		return r.parent.MaxIdleConns()
	}
	return 5
}

func (r *RuntimeOptions) MaxConnsPerHost() int {
	if r.maxConnsPerHost != nil {
		return *r.maxConnsPerHost
	}
	if r.parent != nil {
		return r.parent.MaxConnsPerHost()
	}
	return 10
}

func (r *RuntimeOptions) IgnoreSSL() bool {
	if r.ignoreSSL != nil {
		return *r.ignoreSSL
	}
	if r.parent != nil {
		return r.parent.IgnoreSSL()
	}
	return false
}

func (r *RuntimeOptions) ServerName() string {
	if r.serverName != nil {
		return *r.serverName
	}
	if r.parent != nil {
		return r.parent.ServerName()
	}
	return ""
}

// effectiveCustomCAs returns the custom root CAs in effect: those of the
// nearest configuration in the parent chain that sets any. It returns nil when
// no configuration in the chain sets any, and only then do the system root CAs
// apply.
func (r *RuntimeOptions) effectiveCustomCAs() []*x509.Certificate {
	if len(r.customCAs) > 0 {
		return r.customCAs
	}
	if r.parent != nil {
		return r.parent.effectiveCustomCAs()
	}
	return nil
}

// effectiveClientCert returns the client certificate in effect: the one set by
// the nearest configuration in the parent chain, or nil when none is set.
func (r *RuntimeOptions) effectiveClientCert() *tls.Certificate {
	if r.clientCert != nil {
		return r.clientCert
	}
	if r.parent != nil {
		return r.parent.effectiveClientCert()
	}
	return nil
}

func (r *RuntimeOptions) ProxyType() ProxyType {
	if r.proxyType != nil {
		return *r.proxyType
	}
	if r.parent != nil {
		return r.parent.ProxyType()
	}
	return ""
}

func (r *RuntimeOptions) ProxyAddress() string {
	if r.proxyAddress != nil {
		return *r.proxyAddress
	}
	if r.parent != nil {
		return r.parent.ProxyAddress()
	}
	return ""
}

// BuildHTTPClient creates an http.Client from the runtime options.
func (r *RuntimeOptions) BuildHTTPClient() *http.Client {
	return &http.Client{
		Transport: r.BuildTransport(),
		Timeout:   r.ReadTimeout(),
	}
}

// BuildTransport creates an http.Transport from the runtime options: dial and
// TLS handshake timeouts, connection pool limits, TLS settings (minimum TLS
// 1.2, custom CAs, client certificate, ignore-SSL) and proxy. Without an
// explicit proxy the standard HTTP_PROXY / HTTPS_PROXY / NO_PROXY environment
// variables apply.
func (r *RuntimeOptions) BuildTransport() *http.Transport {
	// Apply the connect timeout to the dialer so WithConnectTimeout takes effect.
	dialer := &net.Dialer{
		Timeout:   r.ConnectTimeout(),
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		MaxIdleConns:          r.MaxIdleConns(),
		MaxConnsPerHost:       r.MaxConnsPerHost(),
		IdleConnTimeout:       r.IdleConnTimeout(),
		TLSHandshakeTimeout:   r.ConnectTimeout(),
		ResponseHeaderTimeout: r.ReadTimeout(),
		ExpectContinueTimeout: 1 * time.Second,
		DisableCompression:    false,
		Proxy:                 http.ProxyFromEnvironment,
	}

	// TLS configuration. Always enforce a modern minimum TLS version.
	// Read the effective TLS settings, which include those inherited from the
	// parent chain. Checking only this configuration's own fields would let a
	// child that merely changes a timeout silently drop the parent's server
	// name, CA and client certificate restrictions.
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if name := r.ServerName(); name != "" {
		// Also used as the SNI value, so it is kept when verification is off.
		tlsConfig.ServerName = name
	}
	if cert := r.effectiveClientCert(); cert != nil {
		// The client certificate (mTLS) is independent of server verification
		// and is sent even with WithIgnoreSSL.
		tlsConfig.Certificates = []tls.Certificate{*cert}
	}
	if r.IgnoreSSL() {
		GetLogger("webull-sdk").Warn("TLS certificate verification is DISABLED (WithIgnoreSSL); do not use in production")
		tlsConfig.InsecureSkipVerify = true // #nosec G402 -- opt-in via WithIgnoreSSL, warned above
	} else if cas := r.effectiveCustomCAs(); len(cas) > 0 {
		pool := x509.NewCertPool()
		for _, cert := range cas {
			pool.AddCert(cert)
		}
		tlsConfig.RootCAs = pool
	}
	transport.TLSClientConfig = tlsConfig

	// Proxy configuration
	if r.ProxyType() != "" && r.ProxyAddress() != "" {
		proxyURL, err := url.Parse(string(r.ProxyType()) + "://" + r.ProxyAddress())
		if err != nil {
			GetLogger("webull-sdk").Warn("invalid proxy configuration, proceeding without proxy",
				"proxy_type", r.ProxyType(), "proxy_address", redactProxyAddress(r.ProxyAddress()))
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return transport
}

// redactProxyAddress hides the user:password part of a proxy address such as
// "user:pass@proxy.example.com:8080" so it never reaches the logs. The
// url.Parse error is not logged for the same reason: it embeds the raw URL.
func redactProxyAddress(addr string) string {
	if i := strings.LastIndex(addr, "@"); i >= 0 {
		return "***@" + addr[i+1:]
	}
	return addr
}
