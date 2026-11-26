package webull

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The httptest TLS server certificate is valid for 127.0.0.1, ::1,
// example.com and *.example.com, and is its own (self-signed) root.
// wrongServerName must not match any of those names.
const (
	validServerName = "example.com"
	wrongServerName = "not-the-server.invalid"
)

func newTLSTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// tlsGet sends a GET request to url through an HTTP client built from opts.
func tlsGet(t *testing.T, opts *RuntimeOptions, url string) error {
	t.Helper()
	client := opts.BuildHTTPClient()
	defer client.CloseIdleConnections()
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// newUnrelatedCA returns a self-signed CA that did not sign any test server.
func newUnrelatedCA(t *testing.T) *x509.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "unrelated test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// A child that only changes a timeout must keep the CA restriction of its parent.
func TestRuntimeOptions_InheritsCustomCAs(t *testing.T) {
	srv := newTLSTestServer(t)

	parent := NewRuntimeOptions().WithCustomCAs(srv.Certificate())
	child := NewRuntimeOptions().WithParent(parent).WithReadTimeout(5 * time.Second)
	if err := tlsGet(t, child, srv.URL); err != nil {
		t.Fatalf("child must inherit the parent's custom CA, got: %v", err)
	}

	// Control: with no custom CA anywhere in the chain the system roots apply,
	// and they do not trust the self-signed test server.
	if err := tlsGet(t, NewRuntimeOptions(), srv.URL); err == nil {
		t.Fatal("system roots must not trust the self-signed test server")
	}
}

// A child that only changes a timeout must keep the server name its parent
// requires; otherwise it would accept a certificate the parent rejects.
func TestRuntimeOptions_InheritsServerName(t *testing.T) {
	srv := newTLSTestServer(t)

	// The child sets its own CA so that any failure can only come from the
	// inherited server name.
	rejecting := NewRuntimeOptions().WithServerName(wrongServerName)
	child := NewRuntimeOptions().WithParent(rejecting).WithCustomCAs(srv.Certificate())
	err := tlsGet(t, child, srv.URL)
	var hostErr x509.HostnameError
	if !errors.As(err, &hostErr) {
		t.Fatalf("the inherited server name %q must be verified against the certificate, got: %v", wrongServerName, err)
	}

	accepting := NewRuntimeOptions().WithServerName(validServerName)
	child = NewRuntimeOptions().WithParent(accepting).WithCustomCAs(srv.Certificate())
	if err := tlsGet(t, child, srv.URL); err != nil {
		t.Fatalf("a valid inherited server name must be accepted, got: %v", err)
	}
}

// The parent's client certificate must be presented by a child that does not
// set its own.
func TestRuntimeOptions_InheritsClientCert(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	srv.TLS = &tls.Config{ClientAuth: tls.RequireAnyClientCert}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	// Any certificate satisfies RequireAnyClientCert; reuse the server's.
	clientCert := srv.TLS.Certificates[0]

	parent := NewRuntimeOptions().WithClientCert(clientCert)
	child := NewRuntimeOptions().WithParent(parent).WithCustomCAs(srv.Certificate())
	if err := tlsGet(t, child, srv.URL); err != nil {
		t.Fatalf("child must present the parent's client certificate, got: %v", err)
	}

	// Control: without a client certificate anywhere the server refuses.
	noCert := NewRuntimeOptions().WithCustomCAs(srv.Certificate())
	if err := tlsGet(t, noCert, srv.URL); err == nil {
		t.Fatal("the server requires a client certificate, but the request succeeded without one")
	}
}

// Custom CAs set on a child replace the inherited ones.
func TestRuntimeOptions_ChildOverridesParentCAs(t *testing.T) {
	srv := newTLSTestServer(t)

	parent := NewRuntimeOptions().WithCustomCAs(newUnrelatedCA(t))
	var unknown x509.UnknownAuthorityError
	if err := tlsGet(t, parent, srv.URL); !errors.As(err, &unknown) {
		t.Fatalf("the parent trusts only an unrelated CA and must reject the server, got: %v", err)
	}

	child := NewRuntimeOptions().WithParent(parent).WithCustomCAs(srv.Certificate())
	if err := tlsGet(t, child, srv.URL); err != nil {
		t.Fatalf("a child's own CAs must replace the parent's, got: %v", err)
	}
}

// A server name set on a child replaces the inherited one.
func TestRuntimeOptions_ChildOverridesParentServerName(t *testing.T) {
	srv := newTLSTestServer(t)

	parent := NewRuntimeOptions().WithServerName(wrongServerName).WithCustomCAs(srv.Certificate())
	var hostErr x509.HostnameError
	if err := tlsGet(t, parent, srv.URL); !errors.As(err, &hostErr) {
		t.Fatalf("the parent requires %q and must reject the server, got: %v", wrongServerName, err)
	}

	child := NewRuntimeOptions().WithParent(parent).WithServerName(validServerName)
	if err := tlsGet(t, child, srv.URL); err != nil {
		t.Fatalf("a child's own server name must replace the parent's, got: %v", err)
	}
}

// WithIgnoreSSL only turns off server verification: the client certificate
// must still be presented and the server name must still be sent as SNI.
func TestRuntimeOptions_IgnoreSSLKeepsClientCertAndServerName(t *testing.T) {
	gotSNI := make(chan string, 1)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	srv.TLS = &tls.Config{
		ClientAuth: tls.RequireAnyClientCert,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			select {
			case gotSNI <- hello.ServerName:
			default:
			}
			return nil, nil
		},
	}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	clientCert := srv.TLS.Certificates[0]
	opts := NewRuntimeOptions().
		WithIgnoreSSL(true).
		WithClientCert(clientCert).
		WithServerName(validServerName)
	if err := tlsGet(t, opts, srv.URL); err != nil {
		t.Fatalf("WithIgnoreSSL must still present the client certificate, got: %v", err)
	}
	if sni := <-gotSNI; sni != validServerName {
		t.Fatalf("SNI = %q, want %q", sni, validServerName)
	}

	// Control: the server rejects a client without a certificate.
	if err := tlsGet(t, NewRuntimeOptions().WithIgnoreSSL(true), srv.URL); err == nil {
		t.Fatal("the server requires a client certificate, but the request succeeded without one")
	}
}
