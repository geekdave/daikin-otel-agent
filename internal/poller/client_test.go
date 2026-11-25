package poller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientFetchSnapshot(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/deviceData/device-123" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"tempIndoor": 21.0})
	}))
	defer server.Close()

	client := NewClient(server.URL, "device-123", StaticTokenSource{Token: "test-token"}, 2*time.Second)
	snapshot, err := client.FetchSnapshot(context.Background())
	if err != nil {
		t.Fatalf("FetchSnapshot error: %v", err)
	}
	if snapshot.Parsed["tempIndoor"] == nil {
		t.Fatalf("expected parsed payload")
	}
}

func TestClientFetchSnapshotUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Unauthorized"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "device-123", StaticTokenSource{Token: "bad"}, 2*time.Second)
	_, err := client.FetchSnapshot(context.Background())
	if err == nil {
		t.Fatalf("expected error for unauthorized response")
	}
}

func TestClientInvalidBaseURL(t *testing.T) {
	client := NewClient(":::", "device-123", StaticTokenSource{Token: "test"}, 2*time.Second)
	_, err := client.FetchSnapshot(context.Background())
	if err == nil {
		t.Fatalf("expected error for invalid base url")
	}
}
