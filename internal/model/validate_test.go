package model

import (
	"encoding/json"
	"math"
	"testing"
)

func TestValidateDeviceData(t *testing.T) {
	for _, tc := range []struct {
		p     map[string]any
		valid bool
	}{{nil, false}, {map[string]any{}, false}, {map[string]any{"message": "offline"}, false}, {map[string]any{"tempIndoor": 19}, true}, {map[string]any{"tempIndoor": json.Number("19")}, true}, {map[string]any{"tempIndoor": 19, "mode": "bad"}, false}, {map[string]any{"tempIndoor": math.Inf(1)}, false}, {map[string]any{"ctIFCOperatingHeatCoolMode": "FAN HEAT"}, true}, {map[string]any{"ctIFCOperatingHeatCoolMode": true}, false}, {map[string]any{"geofencingAway": true}, true}} {
		if got := ValidateDeviceData(tc.p) == nil; got != tc.valid {
			t.Fatalf("%v valid=%t want=%t", tc.p, got, tc.valid)
		}
	}
}
