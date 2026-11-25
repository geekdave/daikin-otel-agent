package telemetry

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/config"
	"github.com/geekdave/daikin-otel-agent/internal/normalizer"
	"github.com/geekdave/daikin-otel-agent/internal/poller"

	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

func TestRawToPrometheusFreshness(t *testing.T) {
	ctx := context.Background()
	m, shutdown, h, e := NewMetrics(ctx, config.Config{DeviceID: "test", PrometheusAddr: "test", OTLPProtocol: "grpc", OTLPEndpoint: "127.0.0.1:1", MaxSnapshotAge: 6 * time.Minute})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { c, cancel := context.WithCancel(ctx); cancel(); shutdown(c) })
	b, e := os.ReadFile("../../testdata/heat.json")
	if e != nil {
		t.Fatal(e)
	}
	r, e := poller.DecodeRawSnapshot(b)
	if e != nil {
		t.Fatal(e)
	}
	s, e := normalizer.Normalize(r)
	if e != nil {
		t.Fatal(e)
	}
	m.RecordSnapshot(s)
	m.RecordPollSuccess(ctx)
	scrape := func() map[string]float64 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
		p := expfmt.NewTextParser(model.LegacyValidation)
		fs, e := p.TextToMetricFamilies(strings.NewReader(w.Body.String()))
		if e != nil {
			t.Fatal(e)
		}
		v := map[string]float64{}
		for k, f := range fs {
			if len(f.Metric) > 0 {
				v[k] = f.Metric[0].GetGauge().GetValue()
			}
		}
		return v
	}
	v := scrape()
	for key, want := range map[string]float64{"hvac_fan_outdoor_rpm": 600, "hvac_fault_active": 0, "hvac_fault_count": 0, "hvac_fault_history_count": 1, "hvac_collection_healthy": 1} {
		if got, ok := v[key]; !ok || got != want {
			t.Fatalf("%s=%v exists=%t want %v", key, got, ok, want)
		}
	}
	m.RecordPollFailure(ctx)
	if scrape()["hvac_collection_healthy"] != 0 {
		t.Fatal("failure not reflected")
	}
	s.Timestamp = time.Now().Add(-7 * time.Minute)
	m.RecordSnapshot(s)
	v = scrape()
	if _, ok := v["hvac_indoor_temperature_C"]; ok {
		t.Fatal("stale temperature exported")
	}
	if v["hvac_snapshot_fresh"] != 0 || v["hvac_snapshot_age_seconds"] < 420 {
		t.Fatal("stale health metadata missing")
	}
}
