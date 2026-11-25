package poller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestTokenManagerRefreshThenLogin(t *testing.T) {
	var refreshCalls int32
	var loginCalls int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/auth/token":
			atomic.AddInt32(&refreshCalls, 1)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"Unauthorized"}`))
		case "/users/auth/login":
			atomic.AddInt32(&loginCalls, 1)
			writeTokenResponse(w, "access-login", "refresh-login", 3600)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	manager := NewTokenManager(server.URL, "user@example.com", "pass", "refresh-token", 2*time.Second)
	ctx := context.Background()

	token, err := manager.AccessToken(ctx)
	if err != nil {
		t.Fatalf("AccessToken error: %v", err)
	}
	if token != "access-login" {
		t.Fatalf("unexpected token: %s", token)
	}
	if atomic.LoadInt32(&refreshCalls) != 1 {
		t.Fatalf("expected refresh call")
	}
	if atomic.LoadInt32(&loginCalls) != 1 {
		t.Fatalf("expected login call")
	}
}

func TestTokenManagerRefreshKeepsExistingRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/auth/token":
			writeTokenResponse(w, "access-refresh", "", 3600)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	manager := NewTokenManager(server.URL, "user@example.com", "", "refresh-token", 2*time.Second)
	ctx := context.Background()

	token, err := manager.AccessToken(ctx)
	if err != nil {
		t.Fatalf("AccessToken error: %v", err)
	}
	if token != "access-refresh" {
		t.Fatalf("unexpected token: %s", token)
	}
	if manager.refresh != "refresh-token" {
		t.Fatalf("expected refresh token retained, got %q", manager.refresh)
	}
}

func TestTokenManagerUsesCachedToken(t *testing.T) {
	manager := NewTokenManager("https://example.com", "", "", "", 2*time.Second)
	manager.token = Token{
		AccessToken:  "cached",
		RefreshToken: "refresh",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(10 * time.Minute),
	}

	token, err := manager.AccessToken(context.Background())
	if err != nil {
		t.Fatalf("AccessToken error: %v", err)
	}
	if token != "cached" {
		t.Fatalf("unexpected token: %s", token)
	}
}

func writeTokenResponse(w http.ResponseWriter, access, refresh string, expires int) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"accessToken":          access,
		"accessTokenExpiresIn": expires,
		"refreshToken":         refresh,
		"tokenType":            "Bearer",
	})
}
