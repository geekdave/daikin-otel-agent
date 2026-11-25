package poller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecodeInvalidPayloads(t *testing.T) {
	for _, s := range []string{`null`, `{}`, `[]`, `{"message":"offline"}`, `{"tempIndoor":"warm"}`, `{"tempIndoor":20} {}`, `{"tempIndoor":20} garbage`} {
		t.Run(s, func(t *testing.T) {
			if _, e := DecodeRawSnapshot([]byte(s)); e == nil {
				t.Fatal("accepted invalid payload")
			}
		})
	}
}
func FuzzDecodeRawSnapshot(f *testing.F) {
	for _, s := range []string{`{"tempIndoor":20,"mode":0}`, `null`, `{"tempIndoor":"bad"}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > MaxResponseBytes {
			return
		}
		r, e := DecodeRawSnapshot(b)
		if e == nil && len(r.Parsed) == 0 {
			t.Fatal("empty decoded snapshot")
		}
	})
}
func TestHTTPErrorRedactionAndLimits(t *testing.T) {
	for _, code := range []int{400, 401, 429, 500, 200} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Retry-After", "120")
				w.WriteHeader(code)
				if code == 200 {
					w.Write([]byte(strings.Repeat("x", MaxResponseBytes+1)))
				} else {
					w.Write([]byte("secret-token"))
				}
			}))
			defer server.Close()
			c := NewClient(server.URL, "test", StaticTokenSource{"token"}, time.Second)
			_, e := c.FetchSnapshot(context.Background())
			if e == nil || strings.Contains(e.Error(), "secret-token") {
				t.Fatalf("unexpected error: %v", e)
			}
			if code != 200 {
				var h *HTTPError
				if !errors.As(e, &h) || h.Status != code {
					t.Fatal(e)
				}
			}
		})
	}
}
func TestRateLimitCooldown(t *testing.T) {
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Retry-After", "600")
		w.WriteHeader(429)
	}))
	defer s.Close()
	c := NewClient(s.URL, "test", StaticTokenSource{"token"}, time.Second)
	c.FetchSnapshot(context.Background())
	c.FetchSnapshot(context.Background())
	if n != 1 {
		t.Fatalf("rate limit ignored: %d requests", n)
	}
}
func TestRetryAfter(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	for _, tc := range []struct {
		raw  string
		want time.Duration
	}{{"2", 2 * time.Second}, {"9999999", time.Hour}, {"-1", 0}, {"bad", 0}, {now.Add(time.Minute).UTC().Format(http.TimeFormat), time.Minute}} {
		if got := parseRetryAfter(tc.raw, now); got != tc.want {
			t.Fatalf("%q got %v want %v", tc.raw, got, tc.want)
		}
	}
}
func TestStaticTokenPrecedence(t *testing.T) {
	s := NewTokenSource("invalid", "leftover@example.com", "", "", "static", time.Second)
	v, e := s.AccessToken(context.Background())
	if e != nil || v != "static" {
		t.Fatalf("%q %v", v, e)
	}
}
func TestUnauthorizedRefreshOnce(t *testing.T) {
	logins, fetches := 0, 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/users/auth/") {
			logins++
			writeTokenResponse(w, "new", "refresh", 3600)
			return
		}
		fetches++
		if r.Header.Get("Authorization") == "Bearer rejected" {
			w.WriteHeader(401)
			return
		}
		w.Write([]byte(`{"tempIndoor":21}`))
	}))
	defer s.Close()
	m := NewTokenManager(s.URL, "test@example.com", "password", "", time.Second)
	m.token = Token{AccessToken: "rejected", ExpiresAt: time.Now().Add(time.Hour)}
	c := NewClient(s.URL, "test", m, time.Second)
	if _, e := c.FetchSnapshot(context.Background()); e != nil {
		t.Fatal(e)
	}
	if logins != 1 || fetches != 2 {
		t.Fatalf("logins=%d fetches=%d", logins, fetches)
	}
}
