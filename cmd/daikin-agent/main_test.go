package main

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/poller"
)

func TestFormatTempValue(t *testing.T) {
	if got := formatTempValue(0, 1, false); got != "0.0" {
		t.Fatalf("expected 0.0, got %s", got)
	}
	if got := formatTempValue(0, 1, true); got != "32.0" {
		t.Fatalf("expected 32.0, got %s", got)
	}
	if got := formatTempValue(math.NaN(), 1, true); got != "n/a" {
		t.Fatalf("expected n/a, got %s", got)
	}
}

func TestTempUnit(t *testing.T) {
	if got := tempUnit(false); got != "C" {
		t.Fatalf("expected C, got %s", got)
	}
	if got := tempUnit(true); got != "F" {
		t.Fatalf("expected F, got %s", got)
	}
}

func TestFmtOptionalInt(t *testing.T) {
	if got := fmtOptionalInt(-1); got != "n/a" {
		t.Fatalf("expected n/a, got %s", got)
	}
	if got := fmtOptionalInt(5); got != "5" {
		t.Fatalf("expected 5, got %s", got)
	}
}

func TestFmtAQAvailable(t *testing.T) {
	if got := fmtAQAvailable(false, 50); got != "n/a" {
		t.Fatalf("expected n/a, got %s", got)
	}
	if got := fmtAQAvailable(true, 50); got != "50" {
		t.Fatalf("expected 50, got %s", got)
	}
}

func TestSplitFaultsByAge(t *testing.T) {
	now := time.Now()
	recentFault := model.Fault{OccurredAt: now.Add(-10 * 24 * time.Hour)}
	oldFault := model.Fault{OccurredAt: now.Add(-40 * 24 * time.Hour)}
	unknownFault := model.Fault{}

	recent, older := splitFaultsByAge([]model.Fault{recentFault, oldFault, unknownFault}, 30*24*time.Hour)
	if len(recent) != 1 {
		t.Fatalf("expected 1 recent fault, got %d", len(recent))
	}
	if len(older) != 2 {
		t.Fatalf("expected 2 older faults, got %d", len(older))
	}
}

func TestFormatFaultTime(t *testing.T) {
	if got := formatFaultTime(time.Time{}); got != "n/a" {
		t.Fatalf("expected n/a, got %s", got)
	}
	timestamp := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := formatFaultTime(timestamp); got != "2024-01-02T03:04:05Z" {
		t.Fatalf("unexpected time format: %s", got)
	}
}

func TestMetricsListenerBindFailure(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if e = startPrometheusServer(context.Background(), l.Addr().String(), http.NotFoundHandler()); e == nil {
		t.Fatal("bind failure hidden")
	}
}
func TestMetricsListenerShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if e := startPrometheusServer(ctx, "127.0.0.1:0", http.NotFoundHandler()); e != nil {
		t.Fatal(e)
	}
	cancel()
}
func TestRetryBackoff(t *testing.T) {
	if got := retryBackoff(1, &poller.HTTPError{Status: 429, RetryAfter: time.Minute}); got != time.Minute {
		t.Fatal(got)
	}
	got := retryBackoff(2, errors.New("network"))
	if got < 4*time.Second || got >= 5*time.Second {
		t.Fatal(got)
	}
}

func TestPermanentErrorDoesNotRetry(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n.Add(1); w.WriteHeader(404) }))
	defer server.Close()
	c := poller.NewClient(server.URL, "test", poller.StaticTokenSource{Token: "test"}, time.Second)
	pollOnce(context.Background(), c, false, false, false, false, nil)
	if n.Load() != 1 {
		t.Fatalf("attempts=%d", n.Load())
	}
}
func TestPollingCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"tempIndoor":20,"mode":0}`)); cancel() }))
	defer server.Close()
	c := poller.NewClient(server.URL, "test", poller.StaticTokenSource{Token: "test"}, time.Second)
	done := make(chan struct{})
	go func() { runPollingLoop(ctx, c, time.Hour, false, false, false, false, nil); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("loop did not cancel")
	}
}

func TestLongRetryAfterDefersInsteadOfBlockingPoll(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.Header().Set("Retry-After", "100")
		w.WriteHeader(429)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	pollOnce(ctx, poller.NewClient(server.URL, "test", poller.StaticTokenSource{Token: "test"}, time.Second), false, false, false, false, nil)
	if n.Load() != 1 || time.Since(start) > time.Second {
		t.Fatal("long retry blocked the poll instead of deferring to cooldown")
	}
}
