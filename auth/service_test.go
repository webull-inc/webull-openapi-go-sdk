package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

func newSvc(t *testing.T, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c := webull.NewClient("key", "secret", webull.RegionUS,
		webull.WithHTTPClient(srv.Client()),
		webull.WithEndpoint(webull.ModuleAPI, strings.TrimPrefix(srv.URL, "https://")),
	)
	return NewService(c)
}

func TestGetConfig(t *testing.T) {
	svc := newSvc(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openapi/config" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token_check_enabled":true}`))
	})
	cfg, err := svc.GetConfig(context.Background())
	if err != nil || !cfg.TokenCheckEnabled {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestTokenCalls_NilAndValidation(t *testing.T) {
	svc := newSvc(t, func(http.ResponseWriter, *http.Request) {
		t.Error("request must not be sent when validation fails")
	})
	ctx := context.Background()

	var ve *webull.ValidationError
	if _, err := svc.CreateToken(ctx, nil); !errors.As(err, &ve) || ve.Field != "request" {
		t.Errorf("CreateToken(nil) = %v", err)
	}
	if _, err := svc.CheckToken(ctx, nil); !errors.As(err, &ve) || ve.Field != "request" {
		t.Errorf("CheckToken(nil) = %v", err)
	}
	if _, err := svc.CheckToken(ctx, &CheckTokenRequest{}); !errors.As(err, &ve) || ve.Field != "token" {
		t.Errorf("CheckToken(empty) = %v", err)
	}
	if _, err := svc.RefreshToken(ctx, &RefreshTokenRequest{}); !errors.As(err, &ve) || ve.Field != "token" {
		t.Errorf("RefreshToken(empty) = %v", err)
	}
}

func TestCreateToken_Sends(t *testing.T) {
	svc := newSvc(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/tokens/create" || r.Method != http.MethodPost {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"t","status":"NORMAL"}`))
	})
	info, err := svc.CreateToken(context.Background(), &CreateTokenRequest{})
	if err != nil || info.Token != "t" || info.Status != "NORMAL" {
		t.Fatalf("info=%+v err=%v", info, err)
	}
}

func TestCheckToken_Sends(t *testing.T) {
	svc := newSvc(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/tokens/check" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"t","status":"NORMAL"}`))
	})
	info, err := svc.CheckToken(context.Background(), &CheckTokenRequest{Token: "t"})
	if err != nil || info.Status != "NORMAL" {
		t.Fatalf("info=%+v err=%v", info, err)
	}
}
