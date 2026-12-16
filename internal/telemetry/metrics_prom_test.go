package telemetry

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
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
	var d struct {
		Panels []struct {
			Title, Type string
			Datasource  struct{ UID string }
			FieldConfig struct {
				Defaults struct {
					Custom struct{ LineWidth float64 }
				}
			}
			Targets []struct{ Expr string }
		}
	}
	if err = json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`(?i)emvue_|rtl_433|grafanacloud-|grafana[.]net`).Match(b) {
		t.Fatal("external datasource dependencies in portable dashboard")
	}
	required := map[string]string{
		"Indoor Temperature (F)":      "hvac_indoor_temperature_C",
		"IFC Operating Mode Timeline": "hvac_ifc_operating_mode_code",
		"Outdoor Mode Timeline":       "hvac_outdoor_mode_code",
	}
	for _, panel := range d.Panels {
		if panel.Datasource.UID != "${DS_PROMETHEUS}" {
			t.Errorf("%s must use the selected Prometheus datasource", panel.Title)
		}
		metric, ok := required[panel.Title]
		if !ok {
			continue
		}
		delete(required, panel.Title)
		if len(panel.Targets) == 0 || !strings.Contains(panel.Targets[0].Expr, metric) {
			t.Errorf("%s must query %s", panel.Title, metric)
		}
		if panel.Title == "Indoor Temperature (F)" {
			if panel.FieldConfig.Defaults.Custom.LineWidth <= 0 {
				t.Fatal("off-mode actual line invisible")
			}
		} else if panel.Type != "state-timeline" {
			t.Errorf("%s must be a state timeline", panel.Title)
		}
	}
	for title := range required {
		t.Errorf("missing panel %s", title)
	}
	if regexp.MustCompile(`and on\(\)`).Match(b) {
		t.Fatal("global filter matching in dashboard")
	}
}
