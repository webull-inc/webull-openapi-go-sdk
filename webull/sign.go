package webull

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	headerAppKey    = "x-app-key"
	headerSignature = "x-signature"
	headerSignAlgo  = "x-signature-algorithm"
	headerSignVer   = "x-signature-version"
	headerNonce     = "x-signature-nonce"
	headerTimestamp = "x-timestamp"
	headerVersion   = "x-version"
	headerHost      = "host"

	algoHMACSHA256 = "HMAC-SHA256"
	signVersion    = "1.0"
	secretTail     = "&"
)

// API x-version header values. These select the API/pagination protocol
// version, not a URL path segment.
const (
	// APIVersionV2 is the legacy pagination protocol (page_index/page_size).
	// Only used by a few historical paginated endpoints.
	APIVersionV2 = "v2"
	// APIVersionV3 is the current protocol (cursor pagination). Default.
	APIVersionV3 = "v3"
)

// defaultAPIVersion is used when a request does not specify a version.
const defaultAPIVersion = APIVersionV3

// signatureParams holds the inputs needed to produce a request signature.
type signatureParams struct {
	appKey    string
	appSecret string
	host      string
	path      string
	query     map[string]string
	body      []byte
	// version is the x-version header value (e.g. "v3"). Empty defaults to v3.
	version string
}

// sign computes the signature and returns all headers that must be set on the request.
// All hosts use HMAC-SHA256 with an uppercase SHA256 body digest.
// It panics if the system's secure random number generator is unavailable,
// since a signature cannot be produced safely without a non-zero nonce.
func sign(p signatureParams) map[string]string {
	nonce := generateNonce()
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")

	// Signing headers — these participate in the signature.
	signHeaders := map[string]string{
		headerAppKey:    p.appKey,
		headerSignAlgo:  algoHMACSHA256,
		headerSignVer:   signVersion,
		headerNonce:     nonce,
		headerTimestamp: timestamp,
		headerHost:      p.host,
	}

	// Merge query params into the signing map.
	merged := make(map[string]string, len(signHeaders)+len(p.query))
	for k, v := range signHeaders {
		merged[k] = v
	}
	for k, v := range p.query {
		if existing, ok := merged[k]; ok {
			// Duplicate key: sort values ascending, join with &.
			vals := []string{existing, v}
			slices.Sort(vals)
			merged[k] = strings.Join(vals, "&")
		} else {
			merged[k] = v
		}
	}

	// Body digest.
	var bodyDigest string
	if len(p.body) > 0 {
		bodyDigest = sha256Hex(p.body)
	}

	signString := buildSignString(p.path, merged, bodyDigest)
	key := p.appSecret + secretTail

	sig := hmacSHA256Sign(key, signString)

	// Return all headers to set (signing headers + signature + version).
	result := make(map[string]string, len(signHeaders)+2)
	for k, v := range signHeaders {
		if k == headerHost {
			continue // Host is set by net/http automatically.
		}
		result[k] = v
	}
	result[headerSignature] = sig
	version := p.version
	if version == "" {
		version = defaultAPIVersion
	}
	result[headerVersion] = version
	return result
}

// buildSignString constructs the string to be signed.
//
//  1. Sort all keys in merged ascending.
//  2. Join as key1=value1&key2=value2&... → str1.
//  3. If path is non-empty: str3 = path + "&" + str1; else str3 = str1 joined with "=".
//  4. Append "&" + bodyDigest if present.
//  5. URL-encode str3 (safe="", i.e. / → %2F), with + replaced by %20.
func buildSignString(path string, merged map[string]string, bodyDigest string) string {
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+merged[k])
	}

	var str3 string
	if path != "" {
		// HTTP REST: path & key1=val1&key2=val2&...
		str3 = path + "&" + strings.Join(pairs, "&")
	} else {
		// gRPC: key1=val1=key2=val2=...
		str3 = strings.Join(pairs, "=")
	}
	if bodyDigest != "" {
		str3 += "&" + bodyDigest
	}

	encoded := url.QueryEscape(str3)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	return encoded
}

// hmacSHA256Sign computes HMAC-SHA256 and returns the base64-encoded result.
func hmacSHA256Sign(key, data string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(data))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// sha256Hex returns the uppercase hex-encoded SHA256 digest of data.
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%X", sum)
}

// generateNonce returns a cryptographically random hex string (32 chars).
// It panics if the system's random number generator fails, as this indicates
// a serious system problem and the nonce must not be zero for security.
func generateNonce() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		panic(fmt.Sprintf("webull: crypto/rand failed: %v (system RNG unavailable)", err))
	}
	return hex.EncodeToString(b)
}

// SignGRPC produces the signature headers needed for gRPC metadata.
// It signs the serialized protobuf request bytes using the client's credentials.
// It is exported for the events package (gRPC and SSE trade events); host is
// accepted for API compatibility and is not part of the signature.
//
// Signing rules for these channels:
//   - Always HMAC-SHA256 regardless of host.
//   - host/port and url are NOT part of the signed parameters.
//   - The body digest is lowercase hex (unlike the HTTP path, which is uppercase).
//
// It panics if the system's secure random number generator is unavailable,
// since a signature cannot be produced safely without a non-zero nonce.
func SignGRPC(c *Client, host string, requestBytes []byte) map[string]string {
	nonce := generateNonce()
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")

	// Signing params: no host and no URI.
	signParams := map[string]string{
		headerAppKey:    c.appKey,
		headerSignAlgo:  algoHMACSHA256,
		headerSignVer:   signVersion,
		headerNonce:     nonce,
		headerTimestamp: timestamp,
	}

	// Body digest of the serialized protobuf bytes (lowercase hex).
	var bodyDigest string
	if len(requestBytes) > 0 {
		bodyDigest = sha256HexLower(requestBytes)
	}

	// No URL path for gRPC signing.
	signString := buildSignString("", signParams, bodyDigest)
	key := c.appSecret + secretTail
	sig := hmacSHA256Sign(key, signString)

	// Output headers sent as gRPC metadata.
	outHeaders := map[string]string{
		headerAppKey:    c.appKey,
		headerSignAlgo:  algoHMACSHA256,
		headerSignVer:   signVersion,
		headerNonce:     nonce,
		headerTimestamp: timestamp,
		headerSignature: sig,
	}
	return outHeaders
}

// sha256HexLower returns the lowercase hex-encoded SHA256 digest of data.
// Used by gRPC signing; the digest is not uppercased.
func sha256HexLower(data []byte) string {
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x", sum)
}
