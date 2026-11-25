package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPollInterval = 180 * time.Second
	minPollInterval     = 120 * time.Second
)

// Config captures environment-driven settings for the agent.
type Config struct {
	DeviceID          string
	AuthToken         string
	Email             string
	Password          string
	RefreshToken      string
	DeviceModel       string
	Location          string
	BaseURL           string
	AuthBaseURL       string
	PollInterval      time.Duration
	MaxSnapshotAge    time.Duration
	DisplayFahrenheit bool

	OTLPEndpoint string
	OTLPProtocol string

	PrometheusAddr string
}

// Load reads configuration from environment variables.
func Load() (Config, error) {
	cfg := Config{
		DeviceID:       strings.TrimSpace(os.Getenv("DAIKIN_DEVICE_ID")),
		AuthToken:      strings.TrimSpace(os.Getenv("DAIKIN_AUTH_TOKEN")),
		Email:          strings.TrimSpace(os.Getenv("DAIKIN_EMAIL")),
		Password:       os.Getenv("DAIKIN_PASSWORD"),
		RefreshToken:   strings.TrimSpace(os.Getenv("DAIKIN_REFRESH_TOKEN")),
		DeviceModel:    strings.TrimSpace(os.Getenv("DAIKIN_DEVICE_MODEL")),
		Location:       strings.TrimSpace(os.Getenv("DAIKIN_LOCATION")),
		BaseURL:        strings.TrimSpace(os.Getenv("DAIKIN_BASE_URL")),
		AuthBaseURL:    strings.TrimSpace(os.Getenv("DAIKIN_AUTH_BASE_URL")),
		OTLPEndpoint:   strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")),
		OTLPProtocol:   strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_PROTOCOL")),
		PrometheusAddr: strings.TrimSpace(os.Getenv("PROMETHEUS_ADDR")),
	}

	interval, err := parsePollInterval(os.Getenv("POLL_INTERVAL"))
	if err != nil {
		return Config{}, err
	}
	cfg.PollInterval = interval
	cfg.MaxSnapshotAge = 2 * interval
	if raw := os.Getenv("MAX_SNAPSHOT_AGE"); raw != "" {
		d, e := time.ParseDuration(raw)
		if e != nil || d < interval {
			return Config{}, errors.New("MAX_SNAPSHOT_AGE must be a duration >= POLL_INTERVAL")
		}
		cfg.MaxSnapshotAge = d
	}

	displayF, err := parseDisplayUnits(os.Getenv("DAIKIN_DISPLAY_UNITS"))
	if err != nil {
		return Config{}, err
	}
	cfg.DisplayFahrenheit = displayF

	missing := []string{}
	if cfg.DeviceID == "" {
		missing = append(missing, "DAIKIN_DEVICE_ID")
	}
	if cfg.BaseURL == "" {
		missing = append(missing, "DAIKIN_BASE_URL")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	if cfg.AuthBaseURL == "" {
		cfg.AuthBaseURL = cfg.BaseURL
	}
	if cfg.Location == "" {
		cfg.Location = "home"
	}

	if cfg.AuthToken == "" {
		if cfg.Email == "" && cfg.RefreshToken == "" && cfg.Password == "" {
			return Config{}, errors.New("missing auth credentials: set DAIKIN_AUTH_TOKEN or DAIKIN_EMAIL/DAIKIN_PASSWORD or DAIKIN_EMAIL/DAIKIN_REFRESH_TOKEN")
		}
		if cfg.Email == "" && cfg.RefreshToken != "" {
			return Config{}, errors.New("DAIKIN_EMAIL is required to use DAIKIN_REFRESH_TOKEN")
		}
		if cfg.Email != "" && cfg.Password == "" && cfg.RefreshToken == "" {
			return Config{}, errors.New("DAIKIN_PASSWORD or DAIKIN_REFRESH_TOKEN is required when DAIKIN_EMAIL is set")
		}
	}

	for _, endpoint := range []string{cfg.BaseURL, cfg.AuthBaseURL} {
		u, e := url.Parse(endpoint)
		if e != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return Config{}, errors.New("Daikin base URLs must be HTTP(S) URLs without credentials, query, or fragment")
		}
		if u.Scheme == "http" && u.Hostname() != "localhost" && !net.ParseIP(u.Hostname()).IsLoopback() {
			return Config{}, errors.New("Daikin base URLs require HTTPS except for loopback test servers")
		}
	}
	if cfg.AuthToken == "" && cfg.Email == "" {
		return Config{}, errors.New("DAIKIN_EMAIL is required for managed authentication")
	}
	if cfg.OTLPEndpoint != "" && strings.Contains(cfg.OTLPEndpoint, "://") {
		u, e := url.Parse(cfg.OTLPEndpoint)
		if e != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return Config{}, errors.New("OTLP endpoint must be HTTP(S) without embedded credentials, query, or fragment")
		}
	}

	return cfg, nil
}

func parsePollInterval(raw string) (time.Duration, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultPollInterval, nil
	}

	if duration, err := time.ParseDuration(raw); err == nil {
		return clampPollInterval(duration)
	}

	seconds, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.New("POLL_INTERVAL must be a duration or seconds")
	}

	return clampPollInterval(time.Duration(seconds) * time.Second)
}

func clampPollInterval(interval time.Duration) (time.Duration, error) {
	if interval < minPollInterval {
		return 0, fmt.Errorf("poll interval must be >= %s", minPollInterval)
	}
	return interval, nil
}

func parseDisplayUnits(raw string) (bool, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" || raw == "c" || raw == "celsius" {
		return false, nil
	}
	if raw == "f" || raw == "fahrenheit" {
		return true, nil
	}
	return false, fmt.Errorf("DAIKIN_DISPLAY_UNITS must be 'c', 'celsius', 'f', or 'fahrenheit'")
}
