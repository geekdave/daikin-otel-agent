package poller

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/model"
)

const MaxResponseBytes = 1 << 20

// HTTPError identifies retryable errors without logging potentially sensitive bodies.
type HTTPError struct {
	Status     int
	RetryAfter time.Duration
}

func (e *HTTPError) Error() string   { return fmt.Sprintf("Daikin API returned HTTP %d", e.Status) }
func (e *HTTPError) Temporary() bool { return e.Status == 429 || e.Status == 408 || e.Status >= 500 }

type Client struct {
	mu              sync.Mutex
	resumeAfter     time.Time
	baseURL, device string
	token           TokenSource
	httpClient      *http.Client
}

func NewClient(baseURL, deviceID string, token TokenSource, timeout time.Duration) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), device: deviceID, token: token, httpClient: newHTTPClient(timeout)}
}
func (c *Client) FetchSnapshot(ctx context.Context) (model.RawSnapshot, error) {
	c.mu.Lock()
	remaining := time.Until(c.resumeAfter)
	c.mu.Unlock()
	if remaining > 0 {
		return model.RawSnapshot{}, &HTTPError{Status: 429, RetryAfter: remaining}
	}
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return model.RawSnapshot{}, fmt.Errorf("invalid base url: %w", err)
	}
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/deviceData/" + c.device
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.token.AccessToken(ctx)
		if err != nil {
			return model.RawSnapshot{}, fmt.Errorf("get access token: %w", err)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return model.RawSnapshot{}, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return model.RawSnapshot{}, fmt.Errorf("fetch device data: %w", transportError(err))
		}
		if resp.StatusCode == 401 && attempt == 0 {
			if m, ok := c.token.(interface{ Invalidate(string) }); ok {
				resp.Body.Close()
				m.Invalidate(token)
				continue
			}
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			resp.Body.Close()
			delay := parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
			if delay > 0 && (resp.StatusCode == 429 || resp.StatusCode == 503) {
				c.mu.Lock()
				c.resumeAfter = time.Now().Add(delay)
				c.mu.Unlock()
			}
			return model.RawSnapshot{}, &HTTPError{Status: resp.StatusCode, RetryAfter: delay}
		}
		payload, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
		resp.Body.Close()
		if err != nil {
			return model.RawSnapshot{}, err
		}
		if len(payload) > MaxResponseBytes {
			return model.RawSnapshot{}, fmt.Errorf("deviceData exceeds %d byte limit", MaxResponseBytes)
		}
		return DecodeRawSnapshot(payload)
	}
	return model.RawSnapshot{}, &HTTPError{Status: 401}
}
func parseRetryAfter(raw string, now time.Time) time.Duration {
	if n, e := strconv.Atoi(raw); e == nil && n > 0 {
		if n > 3600 {
			n = 3600
		}
		return time.Duration(n) * time.Second
	}
	if t, e := http.ParseTime(raw); e == nil && t.After(now) {
		return min(t.Sub(now), time.Hour)
	}
	return 0
}
