package normalizer

import (
	"math"
	"os"
	"testing"

	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/poller"
)

func TestSensorAndFaultFixtures(t *testing.T) {
	for _, mode := range []string{"heat", "cool", "off", "auto", "defrost"} {
		t.Run(mode, func(t *testing.T) {
			b, e := os.ReadFile("../../testdata/" + mode + ".json")
			if e != nil {
				t.Fatal(e)
			}
			raw, e := poller.DecodeRawSnapshot(b)
			if e != nil {
				t.Fatal(e)
			}
			s, e := Normalize(raw)
			if e != nil {
				t.Fatal(e)
			}
			if s.OutdoorFanRPM != 600 {
				t.Fatalf("RPM=%v", s.OutdoorFanRPM)
			}
			if !s.FaultStatusKnown || len(s.CurrentFaults) != 0 || len(s.Faults) != 1 {
				t.Fatalf("fault semantics: %+v", s)
			}
			if math.Abs(s.Measurements["hvac.outdoor.suction.temperature"]-3.55555556) > 0.0001 {
				t.Fatal("suction encoding")
			}
			if _, ok := s.Measurements["hvac.compressor.runtime.raw"]; ok {
				t.Fatal("32-bit sentinel exported")
			}
		})
	}
}
func TestSuctionFallbackAndMissingFan(t *testing.T) {
	s, e := Normalize(model.RawSnapshot{Parsed: map[string]any{"mode": 0, "ctOutdoorSuctionTemperature": 384, "ctTargetODFanRPM": 60}})
	if e != nil {
		t.Fatal(e)
	}
	if math.Abs(s.OutdoorUnitTempC-3.55555556) > 0.0001 || !math.IsNaN(s.OutdoorFanRPM) {
		t.Fatalf("fallback=%v fan=%v", s.OutdoorUnitTempC, s.OutdoorFanRPM)
	}
}
func TestCurrentFaultAvailability(t *testing.T) {
	for _, tc := range []struct {
		code  int
		known bool
		count int
	}{{255, false, 0}, {0, true, 0}, {123, true, 1}} {
		p := map[string]any{"mode": 1, "ctIFCCriticalFault": tc.code, "ctIFCMinorFault": tc.code}
		s, e := Normalize(model.RawSnapshot{Parsed: p})
		if e != nil {
			t.Fatal(e)
		}
		if s.FaultStatusKnown != tc.known || len(s.CurrentFaults) != tc.count*2 {
			t.Fatalf("%+v: %+v", tc, s.CurrentFaults)
		}
	}
}
func TestRejectErrorEnvelope(t *testing.T) {
	if _, e := Normalize(model.RawSnapshot{Parsed: map[string]any{"message": "offline"}}); e == nil {
		t.Fatal("accepted error envelope")
	}
}
func FuzzOutdoorTemperature(f *testing.F) {
	for _, v := range []float64{0, 384, 32767, -400, 1000} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v float64) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		got := outdoorTempFromRaw(v)
		if math.IsNaN(got) {
			t.Fatal("finite input produced NaN")
		}
	})
}

func TestPartialActiveFaultIsKnown(t *testing.T) {
	s, e := Normalize(model.RawSnapshot{Parsed: map[string]any{"mode": 1, "ctOutdoorCriticalFault": 123, "ctOutdoorMinorFault": 255}})
	if e != nil {
		t.Fatal(e)
	}
	if !s.FaultStatusKnown || len(s.CurrentFaults) != 1 {
		t.Fatalf("active fault hidden by unavailable companion status: %+v", s.CurrentFaults)
	}
}
