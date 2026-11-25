package normalizer

import (
	"math"

	"github.com/geekdave/daikin-otel-agent/internal/model"
)

// Field describes a bounded metric mapping. Raw encodings deliberately promise no physical unit.
type Field struct{ Key, Metric, Unit, Encoding string }

var Fields = []Field{
	{"ctOutdoorCoilTemperature", "hvac.outdoor.coil.temperature", "C", "f10"},
	{"ctOutdoorSuctionTemperature", "hvac.outdoor.suction.temperature", "C", "f10"},
	{"ctOutdoorDischargeTemperature", "hvac.outdoor.discharge.temperature", "C", "f10"},
	{"ctOutdoorLiquidTemperature", "hvac.outdoor.liquid.temperature", "C", "f10"},
	{"ctOutdoorDefrostSensorTemperature", "hvac.outdoor.defrost.sensor.temperature", "C", "f10"},
	{"ctOutdoorRequestedIndoorAirflow", "hvac.airflow.requested", "cfm", "u16"},
	{"ctControlAlgorithmHeatDemand", "hvac.control.heat.demand.raw", "", "u8"},
	{"ctControlAlgorithmCoolDemand", "hvac.control.cool.demand.raw", "", "u8"},
	{"ctControlAlgorithmFanDemand", "hvac.control.fan.demand.raw", "", "u8"},
	{"ctOutdoorHeatRequestedDemand", "hvac.outdoor.heat.demand.raw", "", "u8"},
	{"ctOutdoorCoolRequestedDemand", "hvac.outdoor.cool.demand.raw", "", "u8"},
	{"ctOutdoorCompressorRunTime", "hvac.compressor.runtime.raw", "", "u32"},
	{"heatPumpLockoutEnable", "hvac.lockout.heat.pump.enabled", "", "bool"},
	{"heatPumpLockoutTemp", "hvac.lockout.heat.pump.temperature", "C", "c"},
	{"auxHeatLockoutEnable", "hvac.lockout.auxiliary.enabled", "", "bool"},
	{"auxHeatLockoutTemp", "hvac.lockout.auxiliary.temperature", "C", "c"},
	{"AuxHeaterLockoutStatus", "hvac.lockout.auxiliary.active", "", "bool"},
	{"AuxHeaterHeatPumpLockoutStatus", "hvac.lockout.heat.pump.active", "", "bool"},
	{"oneCleanFanActive", "hvac.oneclean.active", "", "bool"},
	{"oneCleanFanDuration", "hvac.oneclean.duration", "h", "u8"},
	{"oneCleanFanSpeed", "hvac.oneclean.speed", "", "u8"},
	{"ctCompressorCurrent", "hvac.compressor.current.raw", "", "u16"},
	{"ctODFanMotorCurrent", "hvac.fan.outdoor.current.raw", "", "u16"},
	{"ctOutdoorSuctionPressure", "hvac.outdoor.suction.pressure.raw", "", "i16"},
	{"ctEEVCoilEEVOpenRate", "hvac.eev.opening.raw", "", "u8"},
	{"ctEEVCoilSuperHeatValue", "hvac.eev.superheat.raw", "", "i16"},
	{"ctEEVCoilSubCoolValue", "hvac.eev.subcool.raw", "", "i16"},
	{"ctSystemCapGasHeat", "hvac.capability.gas.heat", "", "bool"},
	{"ctSystemCapCompressorHeat", "hvac.capability.heat.pump", "", "bool"},
	{"ctSystemCapCool", "hvac.capability.cooling", "", "bool"},
	{"ctSystemCapElectricHeat", "hvac.capability.electric.heat", "", "bool"},
	{"ctSystemCapHumidification", "hvac.capability.humidification", "", "bool"},
	{"aqIndoorAvailable", "hvac.capability.indoor.air.quality", "", "bool"},
	{"aqOutdoorAvailable", "hvac.capability.outdoor.air.quality", "", "bool"},
	{"ctIFCCriticalFault", "hvac.fault.furnace.critical.code", "", "u8"},
	{"ctIFCMinorFault", "hvac.fault.furnace.minor.code", "", "u8"},
	{"ctAHCriticalFault", "hvac.fault.air_handler.critical.code", "", "u8"},
	{"ctAHMinorFault", "hvac.fault.air_handler.minor.code", "", "u8"},
	{"ctOutdoorCriticalFault", "hvac.fault.outdoor.critical.code", "", "u8"},
	{"ctOutdoorMinorFault", "hvac.fault.outdoor.minor.code", "", "u8"},
	{"ctEEVCoilCriticalFault", "hvac.fault.coil.critical.code", "", "u8"},
	{"ctEEVCoilMinorFault", "hvac.fault.coil.minor.code", "", "u8"},
	{"ctStatCriticalFault", "hvac.fault.thermostat.critical.code", "", "u8"},
	{"ctStatMinorFault", "hvac.fault.thermostat.minor.code", "", "u8"},
	{"ctIFCAUXAlarm", "hvac.furnace.aux.alarm.raw", "", "u8"},
	{"ctAHAuxAlarmStatus", "hvac.air.handler.aux.alarm.raw", "", "u8"},
}

func decodeMeasurements(p map[string]any) map[string]float64 {
	out := map[string]float64{}
	for _, f := range Fields {
		raw, ok := p[f.Key]
		if !ok || raw == nil {
			continue
		}
		if f.Encoding == "bool" {
			switch v := raw.(type) {
			case bool:
				if v {
					out[f.Metric] = 1
				} else {
					out[f.Metric] = 0
				}
			default:
				n := floatOrNaN(p, f.Key)
				if n == 0 || n == 1 {
					out[f.Metric] = n
				}
			}
			continue
		}
		n := fieldNumber(raw, f.Encoding)
		if math.IsNaN(n) || math.IsInf(n, 0) {
			continue
		}
		if f.Encoding == "f10" {
			n = outdoorTempFromRaw(n)
		}
		out[f.Metric] = n
	}
	return out
}

var components = []struct{ Name, Prefix string }{{"furnace", "ctIFC"}, {"air_handler", "ctAH"}, {"outdoor", "ctOutdoor"}, {"coil", "ctEEVCoil"}, {"thermostat", "ctStat"}}

func decodeCurrentFaults(p map[string]any) []model.ComponentFault {
	var out []model.ComponentFault
	for _, c := range components {
		for _, severity := range []string{"Critical", "Minor"} {
			n := sanitizeInt(intFromMap(p, c.Prefix+severity+"Fault"))
			if n > 0 {
				out = append(out, model.ComponentFault{Component: c.Name, Severity: severity, Code: n})
			}
		}
	}
	return out
}
func currentFaultStatusKnown(p map[string]any) bool {
	if len(decodeCurrentFaults(p)) > 0 {
		return true
	}
	for _, c := range components {
		if sanitizeInt(intFromMap(p, c.Prefix+"CriticalFault")) >= 0 && sanitizeInt(intFromMap(p, c.Prefix+"MinorFault")) >= 0 {
			return true
		}
	}
	return false
}

func fieldNumber(raw any, encoding string) float64 {
	var n float64
	switch v := raw.(type) {
	case jsonNumber:
		f, e := v.Float64()
		if e != nil {
			return math.NaN()
		}
		n = f
	case float64:
		n = v
	case int:
		n = float64(v)
	default:
		return math.NaN()
	}
	invalid := false
	switch encoding {
	case "u8":
		invalid = n == 255
	case "u16":
		invalid = n == 65535
	case "u32":
		invalid = n == 4294967295
	case "i16":
		invalid = n == 32767 || n == 65535
	case "f10":
		invalid = n == 32767 || n == 65535 || n == 255
	case "c":
		invalid = n == 32767 || n == 65535
	}
	if invalid || math.IsInf(n, 0) {
		return math.NaN()
	}
	return n
}
