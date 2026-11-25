package telemetry

import (
	"context"
	"math"
	"testing"

	"github.com/geekdave/daikin-otel-agent/internal/config"
)

func TestEquipmentStatusToCode(t *testing.T) {
	cases := map[string]int{
		"cooling":             1,
		"overcool_dehumidify": 2,
		"heating":             3,
		"fan_only":            4,
		"idle":                5,
		"unknown":             -1,
		"":                    -1,
	}

	for input, want := range cases {
		if got := equipmentStatusToCode(input); got != want {
			t.Fatalf("equipmentStatusToCode(%q)=%d want %d", input, got, want)
		}
	}
}

func TestOperatingModeToCode(t *testing.T) {
	cases := map[string]int{
		"off":            0,
		"heat":           1,
		"cool":           2,
		"auto":           3,
		"emergency_heat": 4,
		"unknown":        -1,
		"":               -1,
	}

	for input, want := range cases {
		if got := operatingModeToCode(input); got != want {
			t.Fatalf("operatingModeToCode(%q)=%d want %d", input, got, want)
		}
	}
}

func TestOutdoorModeToCode(t *testing.T) {
	cases := map[string]int{
		"HEATING STARTUP": 1,
		"HEATING":         2,
		"DEFROST":         3,
		"STOP":            4,
		"COOLING":         5,
		"unknown":         -1,
		"":                -1,
	}

	for input, want := range cases {
		if got := outdoorModeToCode(input); got != want {
			t.Fatalf("outdoorModeToCode(%q)=%d want %d", input, got, want)
		}
	}
}

func TestIfcOperatingModeToCode(t *testing.T) {
	cases := map[string]int{
		"FAN HEAT":  1,
		"FAN":       2,
		"AUX HEAT":  3,
		"EMER HEAT": 4,
		"FAN COOL":  5,
		"IDLE":      6,
		" idle ":    6,
		"other":     0,
		"":          -1,
	}

	for input, want := range cases {
		if got := ifcOperatingModeToCode(input); got != want {
			t.Fatalf("ifcOperatingModeToCode(%q)=%d want %d", input, got, want)
		}
	}
}

func TestBoolToFloat(t *testing.T) {
	if got := boolToFloat(true); got != 1 {
		t.Fatalf("boolToFloat(true)=%v", got)
	}
	if got := boolToFloat(false); got != 0 {
		t.Fatalf("boolToFloat(false)=%v", got)
	}
}

func TestNormalizeEndpoint(t *testing.T) {
	tests := []struct {
		input    string
		want     string
		insecure bool
	}{
		{"http://localhost:4318", "localhost:4318", true},
		{"https://collector:4317", "collector:4317", false},
		{"collector:4317", "collector:4317", true},
	}

	for _, tt := range tests {
		got, insecure := normalizeEndpoint(tt.input)
		if got != tt.want || insecure != tt.insecure {
			t.Fatalf("normalizeEndpoint(%q)=%q,%v want %q,%v", tt.input, got, insecure, tt.want, tt.insecure)
		}
	}
}

func TestNewOTLPMetricExporterUnsupported(t *testing.T) {
	_, err := newOTLPMetricExporter(context.Background(), config.Config{
		OTLPProtocol: "tcp",
	})
	if err == nil {
		t.Fatalf("expected error for unsupported protocol")
	}
}

func TestNewResourceAttributes(t *testing.T) {
	cfg := config.Config{
		DeviceID:    "device-123",
		DeviceModel: "ONEPLUS",
		Location:    "home",
	}
	res, err := newResource(context.Background(), cfg)
	if err != nil {
		t.Fatalf("newResource error: %v", err)
	}

	attrs := res.Attributes()
	expect := map[string]string{
		"service.name":        "daikin-agent",
		"device.manufacturer": "daikin",
		"device.id":           "device-123",
		"device.model":        "ONEPLUS",
		"location":            "home",
	}

	for _, attr := range attrs {
		if want, ok := expect[string(attr.Key)]; ok {
			if attr.Value.AsString() != want {
				t.Fatalf("attribute %s=%s want %s", attr.Key, attr.Value.AsString(), want)
			}
			delete(expect, string(attr.Key))
		}
	}
	if len(expect) != 0 {
		t.Fatalf("missing attributes: %v", expect)
	}
}

func TestMathIsNaN(t *testing.T) {
	if !mathIsNaN(math.NaN()) {
		t.Fatalf("expected NaN true")
	}
	if mathIsNaN(1.0) {
		t.Fatalf("expected NaN false")
	}
}
