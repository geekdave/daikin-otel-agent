package telemetry

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/config"
	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/normalizer"
)

// TestPrometheusNamesCoverDashboard scrapes the Prometheus handler and checks
// that every hvac_* series referenced by the shipped Grafana dashboard is
// exported under exactly that name. This pins the OTel->Prometheus name
// translation the dashboard depends on (e.g. unit "min" becomes "_minutes").
func TestPrometheusNamesCoverDashboard(t *testing.T) {
	ctx := context.Background()
	cfg := config.Config{
		DeviceID:       "test-device",
		Location:       "home",
		PrometheusAddr: "127.0.0.1:0",
		OTLPProtocol:   "grpc",
		OTLPEndpoint:   "127.0.0.1:1",
	}

	metrics, shutdown, handler, err := NewMetrics(ctx, cfg)
	if err != nil {
		t.Fatalf("NewMetrics error: %v", err)
	}
	t.Cleanup(func() {
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_ = shutdown(canceled)
	})
	if handler == nil {
		t.Fatal("expected prometheus handler")
	}

	values := map[string]float64{}
	for _, f := range normalizer.Fields {
		values[f.Metric] = 0
	}
	metrics.RecordSnapshot(model.Snapshot{
		Measurements:             values,
		FaultStatusKnown:         true,
		Timestamp:                time.Now(),
		EquipmentStatus:          "cooling",
		Mode:                     "cool",
		OutdoorMode:              "COOLING",
		IFCOperatingHeatCoolMode: "FAN COOL",
		AQIndoorAvailable:        true,
		AQOutdoorAvailable:       true,
	})
	metrics.RecordPollSuccess(ctx)
	metrics.RecordPollFailure(ctx)

	req := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	body := rec.Body.String()

	exported := map[string]bool{}
	for _, match := range regexp.MustCompile(`(?m)^(hvac_[A-Za-z0-9_]+)`).FindAllStringSubmatch(body, -1) {
		exported[match[1]] = true
	}
	if len(exported) == 0 {
		t.Fatalf("no hvac_ series in scrape output:\n%s", body)
	}

	dashboard, err := os.ReadFile("../../grafana/daikin-agent-dashboard.json")
	if err != nil {
		t.Fatalf("dashboard not available: %v", err)
	}

	wanted := map[string]bool{}
	for _, match := range regexp.MustCompile(`hvac_[A-Za-z0-9_]+`).FindAllString(string(dashboard), -1) {
		wanted[match] = true
	}
	if len(wanted) == 0 {
		t.Fatal("no hvac_ metric names found in dashboard JSON")
	}

	for name := range wanted {
		if !exported[name] {
			t.Errorf("dashboard queries %s but the agent does not export it", name)
		}
	}
}

func TestDashboardStructure(t *testing.T) {
	b, err := os.ReadFile("../../grafana/daikin-agent-dashboard.json")
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err = json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`emvue_|rtl_433|grafanacloud-`).Match(b) {
		t.Fatal("external datasource dependencies in portable dashboard")
	}
	panels := d["panels"].([]any)
	first := panels[0].(map[string]any)
	custom := first["fieldConfig"].(map[string]any)["defaults"].(map[string]any)["custom"].(map[string]any)
	if custom["lineWidth"].(float64) <= 0 {
		t.Fatal("off-mode actual line invisible")
	}
	if regexp.MustCompile(`and on\(\)`).Match(b) {
		t.Fatal("global filter matching in dashboard")
	}
}
