package model

import (
	"encoding/json"
	"errors"
	"math"
)

// ValidateDeviceData rejects error envelopes and malformed recognized fields, while allowing partial equipment payloads.
func ValidateDeviceData(p map[string]any) error {
	if len(p) == 0 {
		return errors.New("empty deviceData payload")
	}
	recognized := false
	for _, key := range []string{"tempIndoor", "humIndoor", "mode", "equipmentStatus", "ctOutdoorAirTemperature", "fault1Code", "nightModeStart"} {
		v, ok := p[key]
		if !ok {
			continue
		}
		recognized = true
		if !validNumber(v) {
			return errors.New("invalid numeric field " + key)
		}
	}
	if v, ok := p["ctIFCOperatingHeatCoolMode"]; ok {
		recognized = true
		if s, ok := v.(string); !ok || s == "" {
			return errors.New("invalid IFC operating mode")
		}
	}
	if v, ok := p["geofencingAway"]; ok {
		recognized = true
		if _, ok := v.(bool); !ok && !validNumber(v) {
			return errors.New("invalid geofencing status")
		}
	}
	if !recognized {
		return errors.New("unrecognized deviceData payload")
	}
	return nil
}
func validNumber(v any) bool {
	switch n := v.(type) {
	case json.Number:
		f, e := n.Float64()
		return e == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
	case float64:
		return !math.IsNaN(n) && !math.IsInf(n, 0)
	case int, int32, int64, uint, uint32, uint64:
		return true
	}
	return false
}
