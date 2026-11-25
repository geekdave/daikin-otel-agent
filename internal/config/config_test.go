package config

import (
	"testing"
	"time"
)

func TestLoadDefaultsAndDisplayUnits(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")
	t.Setenv("DAIKIN_AUTH_TOKEN", "token")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if cfg.PollInterval != 180*time.Second {
		t.Fatalf("unexpected poll interval: %v", cfg.PollInterval)
	}
	if cfg.DisplayFahrenheit {
		t.Fatalf("expected display fahrenheit false")
	}
	if cfg.Location != "home" {
		t.Fatalf("expected default location 'home', got %q", cfg.Location)
	}
}

func TestLoadDisplayUnitsFahrenheit(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")
	t.Setenv("DAIKIN_AUTH_TOKEN", "token")
	t.Setenv("DAIKIN_DISPLAY_UNITS", "fahrenheit")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if !cfg.DisplayFahrenheit {
		t.Fatalf("expected display fahrenheit true")
	}
}

func TestLoadPollIntervalTooShort(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")
	t.Setenv("DAIKIN_AUTH_TOKEN", "token")
	t.Setenv("POLL_INTERVAL", "30s")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error for short poll interval")
	}
}

func TestLoadRequiresAuth(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error for missing auth")
	}
}

func TestLoadRefreshRequiresEmail(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")
	t.Setenv("DAIKIN_REFRESH_TOKEN", "refresh")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error for missing email with refresh")
	}
}

func TestLoadAuthBaseURLDefaults(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")
	t.Setenv("DAIKIN_AUTH_TOKEN", "token")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if cfg.AuthBaseURL != "https://example.com" {
		t.Fatalf("unexpected auth base url: %s", cfg.AuthBaseURL)
	}
}

func TestLoadDisplayUnitsInvalid(t *testing.T) {
	resetEnv(t)
	t.Setenv("DAIKIN_DEVICE_ID", "device")
	t.Setenv("DAIKIN_BASE_URL", "https://example.com")
	t.Setenv("DAIKIN_AUTH_TOKEN", "token")
	t.Setenv("DAIKIN_DISPLAY_UNITS", "kelvin")

	if _, err := Load(); err == nil {
		t.Fatalf("expected error for invalid display units")
	}
}

func resetEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DAIKIN_DEVICE_ID", "")
	t.Setenv("DAIKIN_BASE_URL", "")
	t.Setenv("DAIKIN_AUTH_TOKEN", "")
	t.Setenv("DAIKIN_EMAIL", "")
	t.Setenv("DAIKIN_PASSWORD", "")
	t.Setenv("DAIKIN_REFRESH_TOKEN", "")
	t.Setenv("DAIKIN_DEVICE_MODEL", "")
	t.Setenv("DAIKIN_LOCATION", "")
	t.Setenv("DAIKIN_AUTH_BASE_URL", "")
	t.Setenv("POLL_INTERVAL", "")
	t.Setenv("MAX_SNAPSHOT_AGE", "")
	t.Setenv("DAIKIN_DISPLAY_UNITS", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "")
	t.Setenv("PROMETHEUS_ADDR", "")
}

func TestDaikinRequiresTLSOutsideLoopback(t *testing.T) {
	for _, key := range []string{"DAIKIN_BASE_URL", "DAIKIN_AUTH_BASE_URL"} {
		for _, tc := range []struct {
			url   string
			valid bool
		}{
			{"https://api.example.com", true},
			{"http://api.example.com", false},
			{"http://192.168.1.10", false},
			{"http://localhost.evil.example", false},
			{"http://localhost:8080", true},
			{"http://127.0.0.1:8080", true},
			{"http://[::1]:8080", true},
		} {
			t.Run(key+tc.url, func(t *testing.T) {
				resetEnv(t)
				t.Setenv("DAIKIN_DEVICE_ID", "test-device")
				t.Setenv("DAIKIN_AUTH_TOKEN", "test-token")
				t.Setenv("DAIKIN_BASE_URL", "https://api.example.com")
				t.Setenv(key, tc.url)
				_, err := Load()
				if (err == nil) != tc.valid {
					t.Fatalf("valid=%t error=%v", tc.valid, err)
				}
			})
		}
	}
}

func TestFreshnessAndURLValidation(t *testing.T) {
	for _, tc := range []struct {
		key, value string
		valid      bool
	}{{"MAX_SNAPSHOT_AGE", "7m", true}, {"MAX_SNAPSHOT_AGE", "30s", false}, {"MAX_SNAPSHOT_AGE", "invalid", false}, {"DAIKIN_BASE_URL", "ftp://example.com", false}, {"DAIKIN_BASE_URL", "https://user:password@example.com", false}, {"DAIKIN_BASE_URL", "https://example.com?token=secret", false}, {"OTEL_EXPORTER_OTLP_ENDPOINT", "https://collector.example/v1/metrics", true}, {"OTEL_EXPORTER_OTLP_ENDPOINT", "https://user:secret@collector", false}} {
		t.Run(tc.key+tc.value, func(t *testing.T) {
			resetEnv(t)
			t.Setenv("MAX_SNAPSHOT_AGE", "")
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
			t.Setenv("DAIKIN_DEVICE_ID", "test")
			t.Setenv("DAIKIN_BASE_URL", "https://example.com")
			t.Setenv("DAIKIN_AUTH_TOKEN", "token")
			t.Setenv(tc.key, tc.value)
			_, e := Load()
			if (e == nil) != tc.valid {
				t.Fatalf("valid=%t error=%v", tc.valid, e)
			}
		})
	}
}
