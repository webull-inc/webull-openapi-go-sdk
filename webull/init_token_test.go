package webull

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestInit_KeepsSetTokenWhen2FADisabled(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openapi/config" {
			t.Errorf("unexpected request %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, map[string]bool{"token_check_enabled": false})
	})
	client.SetToken("manual-token")

	if err := client.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if got := client.getTokenManager().Token(); got != "manual-token" {
		t.Errorf("token after Init = %q, want the token set with SetToken", got)
	}
}

func TestInit_UsesServerTokenWhen2FAEnabled(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/openapi/config":
			writeJSON(w, http.StatusOK, map[string]bool{"token_check_enabled": true})
		case "/auth/tokens/create":
			writeJSON(w, http.StatusOK, map[string]any{"token": "server-token", "expires": 1, "status": "NORMAL"})
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}, WithTokenDir(t.TempDir()))
	client.SetToken("stale-token")

	if err := client.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if got := client.getTokenManager().Token(); got != "server-token" {
		t.Errorf("token after Init = %q, want server-token", got)
	}
}

func TestInit_TokenSentOnRequests(t *testing.T) {
	var seen string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/openapi/config") {
			writeJSON(w, http.StatusOK, map[string]bool{"token_check_enabled": false})
			return
		}
		seen = r.Header.Get(headerAccessToken)
		writeJSON(w, http.StatusOK, map[string]string{})
	})
	client.SetToken("manual-token")
	if err := client.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := client.DoGet(context.Background(), ModuleAPI, "/x", nil, nil); err != nil {
		t.Fatalf("DoGet: %v", err)
	}
	if seen != "manual-token" {
		t.Errorf("%s = %q, want manual-token", headerAccessToken, seen)
	}
}
