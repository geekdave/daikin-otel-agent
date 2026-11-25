package normalizer

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/model"
)

func TestNormalizeBasicFields(t *testing.T) {
	raw := model.RawSnapshot{
		Timestamp: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC),
		Payload:   json.RawMessage(`{"tempIndoor":20.5}`),
		Parsed: map[string]any{
			"tempIndoor":                        20.5,
			"humIndoor":                         40,
			"ctOutdoorAirTemperature":           388, // 38.8F -> 3.777...C
			"humOutdoor":                        50,
			"ctOutdoorDefrostSensorTemperature": 381,
			"hspActive":                         19.5,
			"cspActive":                         24.0,
			"equipmentStatus":                   3,
			"mode":                              1,
			"ctOutdoorMode":                     "Heating      ",
			"ctCurrentCompressorRPS":            10,
			"ctTargetODFanRPM":                  900,
			"ctIFCFanRequestedDemandPercent":    80,
			"ctIFCCurrentFanActualStatus":       100,
			"ctOutdoorPower":                    23,
			"ctIndoorPower":                     1179,
		},
	}

	snapshot, err := Normalize(raw)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}

	if snapshot.Timestamp != raw.Timestamp {
		t.Fatalf("unexpected timestamp: %v", snapshot.Timestamp)
	}

	if snapshot.IndoorTempC != 20.5 {
		t.Fatalf("unexpected indoor temp: %v", snapshot.IndoorTempC)
	}
	if snapshot.IndoorHumPct != 40 {
		t.Fatalf("unexpected indoor hum: %v", snapshot.IndoorHumPct)
	}

	if math.Abs(snapshot.OutdoorTempC-3.777) > 0.01 {
		t.Fatalf("unexpected outdoor temp: %v", snapshot.OutdoorTempC)
	}
	if math.Abs(snapshot.OutdoorUnitTempC-3.389) > 0.01 {
		t.Fatalf("unexpected outdoor unit temp: %v", snapshot.OutdoorUnitTempC)
	}

	if snapshot.HeatSetpointC != 19.5 || snapshot.CoolSetpointC != 24.0 {
		t.Fatalf("unexpected setpoints: %v %v", snapshot.HeatSetpointC, snapshot.CoolSetpointC)
	}

	if snapshot.EquipmentStatus != "heating" || snapshot.Mode != "heat" {
		t.Fatalf("unexpected status/mode: %s %s", snapshot.EquipmentStatus, snapshot.Mode)
	}

	if snapshot.OutdoorMode != "Heating" {
		t.Fatalf("unexpected outdoor mode: %q", snapshot.OutdoorMode)
	}

	if snapshot.FanRequestedPct != 40 {
		t.Fatalf("unexpected fan requested: %v", snapshot.FanRequestedPct)
	}
	if snapshot.IFCFanActualPct != 50 {
		t.Fatalf("unexpected fan actual: %v", snapshot.IFCFanActualPct)
	}

	if snapshot.OutdoorPowerW != 230 {
		t.Fatalf("unexpected outdoor power: %v", snapshot.OutdoorPowerW)
	}
	if snapshot.IndoorPowerRaw != 1179 {
		t.Fatalf("unexpected indoor power: %v", snapshot.IndoorPowerRaw)
	}
}

func TestNormalizeSentinels(t *testing.T) {
	raw := model.RawSnapshot{
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{}`),
		Parsed: map[string]any{
			"ctOutdoorAirTemperature": 255,
			"humIndoor":               65535,
			"ctCurrentCompressorRPS":  32767,
		},
	}

	snapshot, err := Normalize(raw)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}

	if !math.IsNaN(snapshot.OutdoorTempC) {
		t.Fatalf("expected NaN outdoor temp, got %v", snapshot.OutdoorTempC)
	}
	if !math.IsNaN(snapshot.IndoorHumPct) {
		t.Fatalf("expected NaN indoor hum, got %v", snapshot.IndoorHumPct)
	}
	if !math.IsNaN(snapshot.CompressorRPS) {
		t.Fatalf("expected NaN compressor rps, got %v", snapshot.CompressorRPS)
	}
}

func TestNormalizeFaults(t *testing.T) {
	raw := model.RawSnapshot{
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{}`),
		Parsed: map[string]any{
			"fault1Code":      179,
			"fault1Level":     2,
			"fault1Equipment": 3,
			"fault1ZoneNum":   4,
			"fault1SensorNum": 5,
			"fault1Date":      1700000000,
			"fault2Code":      255,
		},
	}

	snapshot, err := Normalize(raw)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}

	if len(snapshot.Faults) != 1 {
		t.Fatalf("expected 1 fault, got %d", len(snapshot.Faults))
	}

	fault := snapshot.Faults[0]
	if fault.Code != 179 || fault.Level != 2 || fault.Equipment != 3 || fault.ZoneNum != 4 || fault.SensorNum != 5 {
		t.Fatalf("unexpected fault fields: %+v", fault)
	}

	expected := time.Unix(1700000000, 0).UTC()
	if !fault.OccurredAt.Equal(expected) {
		t.Fatalf("unexpected fault time: %v", fault.OccurredAt)
	}
}

func TestNormalizeBooleansAndTimes(t *testing.T) {
	raw := model.RawSnapshot{
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{}`),
		Parsed: map[string]any{
			"geofencingAway":    true,
			"schedEnabled":      false,
			"nightModeStart":    32,
			"nightModeStop":     36,
			"fanCirculateStart": 48,
			"fanCirculateStop":  72,
		},
	}

	snapshot, err := Normalize(raw)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}

	if !snapshot.GeofencingAway {
		t.Fatalf("expected geofencing away true")
	}
	if snapshot.ScheduleEnabled {
		t.Fatalf("expected schedule enabled false")
	}

	if snapshot.NightModeStartMins != 480 || snapshot.NightModeStopMins != 540 {
		t.Fatalf("unexpected night mode mins: %d %d", snapshot.NightModeStartMins, snapshot.NightModeStopMins)
	}
	if snapshot.FanCirculateStartMins != 720 || snapshot.FanCirculateStopMins != 1080 {
		t.Fatalf("unexpected fan circulate mins: %d %d", snapshot.FanCirculateStartMins, snapshot.FanCirculateStopMins)
	}
}
