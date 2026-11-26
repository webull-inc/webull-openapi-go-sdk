package webull

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	defaultTokenDir  = "conf"
	defaultTokenFile = "token.txt"
	envTokenDir      = "WEBULL_OPENAPI_TOKEN_DIR" // #nosec G101 -- environment variable name, not a credential

	tokenStatusPending = "PENDING"
	tokenStatusNormal  = "NORMAL"
	tokenStatusInvalid = "INVALID"
	tokenStatusExpired = "EXPIRED"
)

// TokenInfo represents a 2FA access token returned by the API.
type TokenInfo struct {
	Token   string      `json:"token"`
	Expires json.Number `json:"expires"`
	Status  string      `json:"status"`
}

// configResponse is the response from GET /openapi/config.
type configResponse struct {
	TokenCheckEnabled bool `json:"token_check_enabled"`
}

// createTokenRequest is the body for POST /auth/tokens/create.
type createTokenRequest struct {
	Token string `json:"token,omitempty"`
}

// checkTokenRequest is the body for POST /auth/tokens/check.
type checkTokenRequest struct {
	Token string `json:"token"`
}

// refreshTokenRequest is the body for POST /auth/tokens/refresh.
type refreshTokenRequest struct {
	Token string `json:"token"`
}

// TokenManager handles the 2FA token lifecycle: check whether 2FA is enabled,
// load the locally saved token, create a token (re-using the saved one),
// refresh it if it has expired, poll until it is verified, and persist it.
// It is safe for concurrent use.
type TokenManager struct {
	client       *Client
	tokenDir     string
	pollInterval time.Duration
	pollTimeout  time.Duration
	logger       LoggerWithError

	mu    sync.RWMutex
	token string

	// fileMu serializes token file reads/writes so concurrent TokenManagers
	// sharing a token directory don't corrupt the file.
	fileMu sync.Mutex
}

// newTokenManager creates a TokenManager from Client settings.
func newTokenManager(c *Client) *TokenManager {
	dir := c.tokenDir
	if dir == "" {
		dir = os.Getenv(envTokenDir)
	}
	if dir == "" {
		dir = defaultTokenDir
	}
	return &TokenManager{
		client:       c,
		tokenDir:     dir,
		pollInterval: c.pollInterval,
		pollTimeout:  c.pollTimeout,
		logger:       c.NamedLogger("token-manager"),
	}
}

// Token returns the current access token. Empty string if 2FA is not enabled.
// It is safe for concurrent use.
func (tm *TokenManager) Token() string {
	if tm == nil {
		return ""
	}
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.token
}

// Init checks whether 2FA is enabled and, if so, obtains a valid token.
func (tm *TokenManager) Init(ctx context.Context) error {
	enabled, err := tm.checkTokenEnabled(ctx)
	if err != nil {
		tm.logger.ErrorErr("Failed to check 2FA config", err)
		return fmt.Errorf("checking 2FA config: %w", err)
	}
	if !enabled {
		tm.logger.Info("2FA not enabled, skipping token init")
		return nil
	}

	// Try loading a previously persisted token.
	localToken := tm.loadFromFile()

	// Create (or re-create) a server-side token.
	info, err := tm.createToken(ctx, localToken)
	if err != nil {
		tm.logger.ErrorErr("Failed to create token", err)
		return fmt.Errorf("creating token: %w", err)
	}

	tm.logger.Info("Token created",
		"status", info.Status,
		"expires", info.Expires)

	if info.Status == tokenStatusNormal {
		tm.setToken(info.Token)
		tm.saveToFile(info)
		tm.logger.Info("Token verified", "status", info.Status)
		return nil
	}

	if info.Status == tokenStatusExpired {
		info, err = tm.refreshToken(ctx, info.Token)
		if err != nil {
			tm.logger.ErrorErr("Failed to refresh token", err)
			return fmt.Errorf("refreshing token: %w", err)
		}
		if info.Status == tokenStatusNormal {
			tm.setToken(info.Token)
			tm.saveToFile(info)
			tm.logger.Info("Token refreshed successfully", "status", info.Status)
			return nil
		}
	}

	// Poll until NORMAL or timeout.
	info, err = tm.pollToken(ctx, info.Token)
	if err != nil {
		return err
	}
	tm.setToken(info.Token)
	tm.saveToFile(info)
	return nil
}

// setToken sets the token in a thread-safe manner.
func (tm *TokenManager) setToken(token string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.token = token
}

func (tm *TokenManager) checkTokenEnabled(ctx context.Context) (bool, error) {
	var resp configResponse
	err := tm.client.DoGet(ctx, ModuleAPI, "/openapi/config", nil, &resp)
	if err != nil {
		return false, err
	}
	return resp.TokenCheckEnabled, nil
}

func (tm *TokenManager) createToken(ctx context.Context, existingToken string) (*TokenInfo, error) {
	req := createTokenRequest{Token: existingToken}
	var info TokenInfo
	err := tm.client.DoPost(ctx, ModuleAPI, "/auth/tokens/create", req, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (tm *TokenManager) checkToken(ctx context.Context, token string) (*TokenInfo, error) {
	req := checkTokenRequest{Token: token}
	var info TokenInfo
	err := tm.client.DoPost(ctx, ModuleAPI, "/auth/tokens/check", req, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (tm *TokenManager) refreshToken(ctx context.Context, token string) (*TokenInfo, error) {
	req := refreshTokenRequest{Token: token}
	var info TokenInfo
	err := tm.client.DoPost(ctx, ModuleAPI, "/auth/tokens/refresh", req, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (tm *TokenManager) pollToken(ctx context.Context, token string) (*TokenInfo, error) {
	deadline := time.Now().Add(tm.pollTimeout)
	tm.logger.Info("Starting token poll",
		"timeout", tm.pollTimeout,
		"interval", tm.pollInterval)

	iteration := 0
	for {
		iteration++
		if time.Now().After(deadline) {
			// The caller receives this as an error; no ERROR log is needed.
			return nil, fmt.Errorf("webull: 2FA token poll timed out after %s (status still PENDING)", tm.pollTimeout)
		}

		info, err := tm.checkToken(ctx, token)
		if err != nil {
			return nil, fmt.Errorf("polling token: %w", err)
		}

		switch info.Status {
		case tokenStatusNormal:
			tm.logger.Info("Token verified after polling",
				"iterations", iteration,
				"status", info.Status)
			return info, nil
		case tokenStatusInvalid, tokenStatusExpired:
			return nil, fmt.Errorf("webull: token status %s during poll", info.Status)
		case tokenStatusPending:
			// Pending is the expected steady state while the user approves the
			// 2FA request; log at DEBUG so it does not spam the log each poll.
			tm.logger.Debug("Token pending, waiting for verification",
				"iteration", iteration,
				"interval", tm.pollInterval)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(tm.pollInterval):
			}
		default:
			return nil, fmt.Errorf("webull: unexpected token status: %s", info.Status)
		}
	}
}

func (tm *TokenManager) tokenFilePath() string {
	return filepath.Join(tm.tokenDir, defaultTokenFile)
}

func (tm *TokenManager) loadFromFile() string {
	tm.fileMu.Lock()
	defer tm.fileMu.Unlock()

	path := tm.tokenFilePath()
	data, err := os.ReadFile(path) // #nosec G304 -- path is inside the user-configured token directory
	if err != nil {
		tm.logger.Debug("Token file not found or unreadable", "path", path, "err", err)
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) == 0 || lines[0] == "" {
		tm.logger.Debug("Token file is empty", "path", path)
		return ""
	}
	token := strings.TrimSpace(lines[0])
	// Desensitize token for logging
	masked := maskToken(token)
	tm.logger.Info("Loaded token from file", "path", path, "token", masked)
	return token
}

func (tm *TokenManager) saveToFile(info *TokenInfo) {
	tm.fileMu.Lock()
	defer tm.fileMu.Unlock()

	path := tm.tokenFilePath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		tm.logger.ErrorErr("Failed to create token directory", err, "path", path)
		return
	}
	content := fmt.Sprintf("%s\n%s\n%s\n", info.Token, info.Expires, info.Status)

	// Write to a temp file then atomically rename, so a concurrent or
	// interrupted write can never leave a half-written token file behind.
	tmp, err := os.CreateTemp(dir, defaultTokenFile+".tmp-*")
	if err != nil {
		tm.logger.ErrorErr("Failed to create temp token file", err, "path", path)
		return
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		tm.logger.ErrorErr("Failed to chmod temp token file", err, "path", tmpName)
		return
	}
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		tm.logger.ErrorErr("Failed to write temp token file", err, "path", tmpName)
		return
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		tm.logger.ErrorErr("Failed to close temp token file", err, "path", tmpName)
		return
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		tm.logger.ErrorErr("Failed to save token file", err, "path", path)
		return
	}
	// Desensitize token for logging
	masked := maskToken(info.Token)
	tm.logger.Info("Saved token to file", "path", path, "token", masked, "expires", info.Expires, "status", info.Status)
}

// maskToken desensitizes a token for safe logging, following the company
// security baseline: show at most the first 6 characters followed by "***",
// never the tail. Tokens of 6 characters or fewer are fully hidden.
func maskToken(token string) string {
	const keep = 6
	if len(token) <= keep {
		return "******"
	}
	return token[:keep] + "***"
}
