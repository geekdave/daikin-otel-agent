package poller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCredentialsAreNotRedirected(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		for _, flow := range []string{"login", "refresh", "device"} {
			t.Run(http.StatusText(status)+"/"+flow, func(t *testing.T) {
				var received atomic.Int32
				target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					received.Add(1)
					writeTokenResponse(w, "redirected-token", "", 3600)
				}))
				defer target.Close()
				origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, target.URL, status)
				}))
				defer origin.Close()
				var err error
				switch flow {
				case "login":
					_, err = NewTokenManager(origin.URL, "user@example.com", "test-password", "", time.Second).AccessToken(context.Background())
				case "refresh":
					_, err = NewTokenManager(origin.URL, "user@example.com", "", "test-refresh", time.Second).AccessToken(context.Background())
				case "device":
					_, err = NewClient(origin.URL, "private-device", StaticTokenSource{Token: "test-token"}, time.Second).FetchSnapshot(context.Background())
				}
				if err == nil {
					t.Fatal("redirect accepted")
				}
				if received.Load() != 0 {
					t.Fatal("authenticated request reached redirect target")
				}
			})
		}
	}
}

func TestTransportErrorOmitsRequestURL(t *testing.T) {
	cause := context.DeadlineExceeded
	err := transportError(&url.Error{Op: "Get", URL: "https://example.com/deviceData/private-device", Err: cause})
	if strings.Contains(err.Error(), "private-device") || !errors.Is(err, cause) {
		t.Fatalf("transport error must preserve cause without request URL: %v", err)
	}
}
