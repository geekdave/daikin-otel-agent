package normalizer

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/model"
)

const (
	sentinelNotInstalled  = 255
	sentinelInvalid16     = 65535
	sentinelInvalidSigned = 32767
)

// Normalize converts a RawSnapshot into the canonical Snapshot.
func Normalize(raw model.RawSnapshot) (model.Snapshot, error) {
	if raw.Parsed == nil {
		return model.Snapshot{}, errors.New("raw snapshot missing parsed payload")
	}

	if err := model.ValidateDeviceData(raw.Parsed); err != nil {
		return model.Snapshot{}, err
	}
	indoorTemp := floatOrNaN(raw.Parsed, "tempIndoor")
	indoorHum := floatOrNaN(raw.Parsed, "humIndoor")

	outdoorTemp := decodeOutdoorTemp(raw.Parsed)
	outdoorHum := floatOrNaN(raw.Parsed, "humOutdoor")
	outdoorUnitTemp := decodeOutdoorUnitTemp(raw.Parsed)

	heatSetpoint := floatOrNaN(raw.Parsed, "hspActive")
	if math.IsNaN(heatSetpoint) {
		heatSetpoint = floatOrNaN(raw.Parsed, "hspHome")
	}
	coolSetpoint := floatOrNaN(raw.Parsed, "cspActive")
	if math.IsNaN(coolSetpoint) {
		coolSetpoint = floatOrNaN(raw.Parsed, "cspHome")
	}
	heatSetpointSched := floatOrNaN(raw.Parsed, "hspSched")
	coolSetpointSched := floatOrNaN(raw.Parsed, "cspSched")
	heatSetpointAway := floatOrNaN(raw.Parsed, "hspAway")
	coolSetpointAway := floatOrNaN(raw.Parsed, "cspAway")

	humiditySetpoint := floatOrNaN(raw.Parsed, "humSP")
	dehumSetpoint := floatOrNaN(raw.Parsed, "dehumSP")

	equipmentStatus := decodeEquipmentStatus(intFromMap(raw.Parsed, "equipmentStatus"))
	mode := decodeMode(intFromMap(raw.Parsed, "mode"))

	outdoorMode := strings.TrimSpace(stringFromMap(raw.Parsed, "ctOutdoorMode"))
	ifcOperatingMode := strings.TrimSpace(stringFromMap(raw.Parsed, "ctIFCOperatingHeatCoolMode"))

	compressorRPS := floatOrNaN(raw.Parsed, "ctCurrentCompressorRPS")
	outdoorFanRPM := floatOrNaN(raw.Parsed, "ctOutdoorFanRPM")
	fanRequested := halfPercent(floatOrNaN(raw.Parsed, "ctIFCFanRequestedDemandPercent"))
	fanActual := halfPercent(floatOrNaN(raw.Parsed, "ctControlAlgorithmFanDemand"))
	ahFanDemand := halfPercent(floatOrNaN(raw.Parsed, "ctAHFanCurrentDemandStatus"))
	ahFanRequested := halfPercent(floatOrNaN(raw.Parsed, "ctAHFanRequestedDemand"))
	outdoorDehumRequested := halfPercent(floatOrNaN(raw.Parsed, "ctOutdoorDeHumidificationRequestedDemand"))
	ifcCoolRequested := halfPercent(floatOrNaN(raw.Parsed, "ctIFCCoolRequestedDemandPercent"))
	ifcHeatRequested := halfPercent(floatOrNaN(raw.Parsed, "ctIFCHeatRequestedDemandPercent"))
	ifcFanActual := halfPercent(floatOrNaN(raw.Parsed, "ctIFCCurrentFanActualStatus"))
	ifcCoolActual := halfPercent(floatOrNaN(raw.Parsed, "ctIFCCurrentCoolActualStatus"))
	ifcHeatActual := halfPercent(floatOrNaN(raw.Parsed, "ctIFCCurrentHeatActualStatus"))
	ahAirflow := floatOrNaN(raw.Parsed, "ctAHCurrentIndoorAirflow")
	ifcAirflow := floatOrNaN(raw.Parsed, "ctIFCIndoorBlowerAirflow")
	compressorCurrent := floatOrNaN(raw.Parsed, "ctCompressorCurrent")
	odCompressorDCVoltage := floatOrNaN(raw.Parsed, "ctODCompressorDCVoltage")
	outdoorFan2Current := floatOrNaN(raw.Parsed, "ctOutdoorFan2Current")
	odFanMotorCurrent := floatOrNaN(raw.Parsed, "ctODFanMotorCurrent")
	outdoorSuctionTemp := floatOrNaN(raw.Parsed, "ctOutdoorSuctionTemperature")
	eevCoilSuctionTemp := floatOrNaN(raw.Parsed, "ctEEVCoilSuctionTemperature")
	eevCoilLiquidTemp := floatOrNaN(raw.Parsed, "ctEEVCoilLiquidTemperature")
	ahSuctionTemp := floatOrNaN(raw.Parsed, "ctAHSuctionTemperature")
	ahLiquidTemp := floatOrNaN(raw.Parsed, "ctAHLiquidTemperature")
	ahSuperHeat := floatOrNaN(raw.Parsed, "ctAHSuperHeatValue")
	indoorSuperHeatAvg := floatOrNaN(raw.Parsed, "ctIndoorSHMovingAvg")
	eevCoilSubCool := floatOrNaN(raw.Parsed, "ctEEVCoilSubCoolValue")
	odSubCoolCorrected := floatOrNaN(raw.Parsed, "ODAvgSubCoolTempCorrected")
	outdoorHighPressure := floatOrNaN(raw.Parsed, "ctOutdoorHighPressure")
	eevCoilPressure := floatOrNaN(raw.Parsed, "ctEEVCoilPressureSensor")
	outdoorDefrostSensorTemp := floatOrNaN(raw.Parsed, "ctOutdoorDefrostSensorTemperature")
	outdoorDefrostInterval := floatOrNaN(raw.Parsed, "ctOutdoorDefrostInterval")
	outdoorForceDefrost := boolFromMap(raw.Parsed, "ctOutdoorForceDefrost")
	outdoorDefrostHeat := floatOrNaN(raw.Parsed, "ctOutdoorDefrostHeat")
	outdoorHeatMaxRPS := floatOrNaN(raw.Parsed, "ctOutdoorHeatMaxRPS")
	outdoorCoolMaxRPS := floatOrNaN(raw.Parsed, "ctOutdoorCoolMaxRPS")
	outdoorHeatMaxRPSOffset := floatOrNaN(raw.Parsed, "ctOutdoorHeatMaxRPSOffset")
	outdoorCoolMaxRPSOffset := floatOrNaN(raw.Parsed, "ctOutdoorCoolMaxRPSOffset")
	gasHeatOnDelay := floatOrNaN(raw.Parsed, "ctIFCGasHeatOnDelay")
	gasHeatOffDelay := floatOrNaN(raw.Parsed, "ctIFCGasHeatOffDelay")
	heatingRatedPower := floatOrNaN(raw.Parsed, "ctHeatingRatedPower")
	coolingRatedPower := floatOrNaN(raw.Parsed, "ctCoolingRatedPower")
	ratedPowerUpperLimit := floatOrNaN(raw.Parsed, "ctRatedPowerUpperLimit")

	outdoorPower := floatOrNaN(raw.Parsed, "ctOutdoorPower")
	if !math.IsNaN(outdoorPower) {
		outdoorPower = outdoorPower * 10
	}
	indoorPower := floatOrNaN(raw.Parsed, "ctIndoorPower")

	geofencingAway := boolFromMap(raw.Parsed, "geofencingAway")
	geofencingEnabled := boolFromMap(raw.Parsed, "geofencingEnabled")
	scheduleEnabled := boolFromMap(raw.Parsed, "schedEnabled")
	scheduleOverride := sanitizeInt(intFromMap(raw.Parsed, "schedOverride"))
	scheduleOverrideDuration := sanitizeInt(intFromMap(raw.Parsed, "schedOverrideDuration"))

	fanCirculateMode := sanitizeInt(intFromMap(raw.Parsed, "fanCirculate"))
	fanCirculateActive := boolFromMap(raw.Parsed, "fanCirculateActive")
	fanCirculateSpeed := sanitizeInt(intFromMap(raw.Parsed, "fanCirculateSpeed"))
	fanCirculateDuration := sanitizeInt(intFromMap(raw.Parsed, "fanCirculateDuration"))
	fanCirculateStart := timeUnitsToMinutes(intFromMap(raw.Parsed, "fanCirculateStart"))
	fanCirculateStop := timeUnitsToMinutes(intFromMap(raw.Parsed, "fanCirculateStop"))

	nightModeActive := boolFromMap(raw.Parsed, "nightModeActive")
	nightModeEnabled := boolFromMap(raw.Parsed, "nightModeEnabled")
	nightModeLightBarAllowed := boolFromMap(raw.Parsed, "nightModeLightBarAllowed")
	nightModeStart := timeUnitsToMinutes(intFromMap(raw.Parsed, "nightModeStart"))
	nightModeStop := timeUnitsToMinutes(intFromMap(raw.Parsed, "nightModeStop"))

	oneCleanFanActive := boolFromMap(raw.Parsed, "oneCleanFanActive")
	oneCleanFanSpeed := sanitizeInt(intFromMap(raw.Parsed, "oneCleanFanSpeed"))
	oneCleanFanDuration := sanitizeInt(intFromMap(raw.Parsed, "oneCleanFanDuration"))
	oneCleanParticleTrigger := sanitizeInt(intFromMap(raw.Parsed, "oneCleanParticleTrigger"))

	aqIndoorAvailable := boolFromMap(raw.Parsed, "aqIndoorAvailable")
	aqOutdoorAvailable := boolFromMap(raw.Parsed, "aqOutdoorAvailable")
	aqIndoorValue := floatOrNaN(raw.Parsed, "aqIndoorValue")
	aqOutdoorValue := floatOrNaN(raw.Parsed, "aqOutdoorValue")
	aqOutdoorOzone := floatOrNaN(raw.Parsed, "aqOutdoorOzone")
	aqOutdoorParticles := floatOrNaN(raw.Parsed, "aqOutdoorParticles")
	aqOutdoorLevel := sanitizeInt(intFromMap(raw.Parsed, "aqOutdoorLevel"))
	aqIndoorParticlesLevel := sanitizeInt(intFromMap(raw.Parsed, "aqIndoorParticlesLevel"))
	aqIndoorVOCLevel := sanitizeInt(intFromMap(raw.Parsed, "aqIndoorVOCLevel"))

	weatherTodayTemp := floatOrNaN(raw.Parsed, "weatherTodayTempC")
	weatherTodayHum := floatOrNaN(raw.Parsed, "weatherTodayHum")
	weatherTodayIcon := stringFromMap(raw.Parsed, "weatherTodayIcon")
	weatherDay1Temp := floatOrNaN(raw.Parsed, "weatherDay1TempC")
	weatherDay1Hum := floatOrNaN(raw.Parsed, "weatherDay1Hum")
	weatherDay1Icon := stringFromMap(raw.Parsed, "weatherDay1Icon")
	weatherDay2Temp := floatOrNaN(raw.Parsed, "weatherDay2TempC")
	weatherDay2Hum := floatOrNaN(raw.Parsed, "weatherDay2Hum")
	weatherDay2Icon := stringFromMap(raw.Parsed, "weatherDay2Icon")
	weatherDay3Temp := floatOrNaN(raw.Parsed, "weatherDay3TempC")
	weatherDay3Hum := floatOrNaN(raw.Parsed, "weatherDay3Hum")
	weatherDay3Icon := stringFromMap(raw.Parsed, "weatherDay3Icon")
	weatherDay4Temp := floatOrNaN(raw.Parsed, "weatherDay4TempC")
	weatherDay4Hum := floatOrNaN(raw.Parsed, "weatherDay4Hum")
	weatherDay4Icon := stringFromMap(raw.Parsed, "weatherDay4Icon")
	weatherDay5Temp := floatOrNaN(raw.Parsed, "weatherDay5TempC")
	weatherDay5Hum := floatOrNaN(raw.Parsed, "weatherDay5Hum")
	weatherDay5Icon := stringFromMap(raw.Parsed, "weatherDay5Icon")

	outdoorCoolStages := sanitizeInt(intFromMap(raw.Parsed, "ctOutdoorNoofCoolStages"))
	outdoorHeatStages := sanitizeInt(intFromMap(raw.Parsed, "ctOutdoorNoofHeatStages"))
	capEmergencyHeat := boolFromMap(raw.Parsed, "ctSystemCapEmergencyHeat")
	capCompressorHeat := boolFromMap(raw.Parsed, "ctSystemCapCompressorHeat")
	capCool := boolFromMap(raw.Parsed, "ctSystemCapCool")
	capDehum := boolFromMap(raw.Parsed, "ctSystemCapDehumidification")
	capElectricHeat := boolFromMap(raw.Parsed, "ctSystemCapElectricHeat")
	capGasHeat := boolFromMap(raw.Parsed, "ctSystemCapGasHeat")
	capHeat := boolFromMap(raw.Parsed, "ctSystemCapHeat")
	capHumidification := boolFromMap(raw.Parsed, "ctSystemCapHumidification")
	capVentilation := boolFromMap(raw.Parsed, "ctSystemCapVentilation")
	modeEmHeatAvailable := boolFromMap(raw.Parsed, "modeEmHeatAvailable")

	faults := decodeFaults(raw.Parsed)

	return model.Snapshot{
		Timestamp:                    raw.Timestamp,
		Measurements:                 decodeMeasurements(raw.Parsed),
		CurrentFaults:                decodeCurrentFaults(raw.Parsed),
		FaultStatusKnown:             currentFaultStatusKnown(raw.Parsed),
		IndoorTempC:                  indoorTemp,
		IndoorHumPct:                 indoorHum,
		OutdoorTempC:                 outdoorTemp,
		OutdoorHumPct:                outdoorHum,
		OutdoorUnitTempC:             outdoorUnitTemp,
		HeatSetpointC:                heatSetpoint,
		CoolSetpointC:                coolSetpoint,
		HeatSetpointScheduleC:        heatSetpointSched,
		CoolSetpointScheduleC:        coolSetpointSched,
		HeatSetpointAwayC:            heatSetpointAway,
		CoolSetpointAwayC:            coolSetpointAway,
		HumiditySetpointPct:          humiditySetpoint,
		DehumidifySetpointPct:        dehumSetpoint,
		EquipmentStatus:              equipmentStatus,
		Mode:                         mode,
		OutdoorMode:                  outdoorMode,
		IFCOperatingHeatCoolMode:     ifcOperatingMode,
		CompressorRPS:                compressorRPS,
		OutdoorFanRPM:                outdoorFanRPM,
		FanRequestedPct:              fanRequested,
		FanActualPct:                 fanActual,
		AHFanDemandPct:               ahFanDemand,
		AHFanRequestedPct:            ahFanRequested,
		OutdoorDehumRequestedPct:     outdoorDehumRequested,
		IFCCoolRequestedPct:          ifcCoolRequested,
		IFCHeatRequestedPct:          ifcHeatRequested,
		IFCFanActualPct:              ifcFanActual,
		IFCCoolActualPct:             ifcCoolActual,
		IFCHeatActualPct:             ifcHeatActual,
		AHIndoorAirflowCFM:           ahAirflow,
		IFCIndoorBlowerAirflowCFM:    ifcAirflow,
		CompressorCurrentRaw:         compressorCurrent,
		ODCompressorDCVoltageRaw:     odCompressorDCVoltage,
		OutdoorFan2CurrentRaw:        outdoorFan2Current,
		ODFanMotorCurrentRaw:         odFanMotorCurrent,
		OutdoorSuctionTempRaw:        outdoorSuctionTemp,
		EEVCoilSuctionTempRaw:        eevCoilSuctionTemp,
		EEVCoilLiquidTempRaw:         eevCoilLiquidTemp,
		AHSuctionTempRaw:             ahSuctionTemp,
		AHLiquidTempRaw:              ahLiquidTemp,
		AHSuperHeatRaw:               ahSuperHeat,
		IndoorSuperHeatMovingAvgRaw:  indoorSuperHeatAvg,
		EEVCoilSubCoolRaw:            eevCoilSubCool,
		ODSubCoolTempCorrectedRaw:    odSubCoolCorrected,
		OutdoorHighPressureRaw:       outdoorHighPressure,
		EEVCoilPressureRaw:           eevCoilPressure,
		OutdoorDefrostSensorTempRaw:  outdoorDefrostSensorTemp,
		OutdoorDefrostIntervalRaw:    outdoorDefrostInterval,
		OutdoorForceDefrost:          outdoorForceDefrost,
		OutdoorDefrostHeatRaw:        outdoorDefrostHeat,
		OutdoorHeatMaxRPS:            outdoorHeatMaxRPS,
		OutdoorCoolMaxRPS:            outdoorCoolMaxRPS,
		OutdoorHeatMaxRPSOffset:      outdoorHeatMaxRPSOffset,
		OutdoorCoolMaxRPSOffset:      outdoorCoolMaxRPSOffset,
		GasHeatOnDelayRaw:            gasHeatOnDelay,
		GasHeatOffDelayRaw:           gasHeatOffDelay,
		HeatingRatedPowerRaw:         heatingRatedPower,
		CoolingRatedPowerRaw:         coolingRatedPower,
		RatedPowerUpperLimitRaw:      ratedPowerUpperLimit,
		OutdoorPowerW:                outdoorPower,
		IndoorPowerRaw:               indoorPower,
		GeofencingAway:               geofencingAway,
		GeofencingEnabled:            geofencingEnabled,
		ScheduleEnabled:              scheduleEnabled,
		ScheduleOverride:             scheduleOverride,
		ScheduleOverrideDurationMins: scheduleOverrideDuration,
		FanCirculateMode:             fanCirculateMode,
		FanCirculateActive:           fanCirculateActive,
		FanCirculateSpeed:            fanCirculateSpeed,
		FanCirculateDuration:         fanCirculateDuration,
		FanCirculateStartMins:        fanCirculateStart,
		FanCirculateStopMins:         fanCirculateStop,
		NightModeActive:              nightModeActive,
		NightModeEnabled:             nightModeEnabled,
		NightModeLightBarAllowed:     nightModeLightBarAllowed,
		NightModeStartMins:           nightModeStart,
		NightModeStopMins:            nightModeStop,
		OneCleanFanActive:            oneCleanFanActive,
		OneCleanFanSpeed:             oneCleanFanSpeed,
		OneCleanFanDurationHours:     oneCleanFanDuration,
		OneCleanParticleTrigger:      oneCleanParticleTrigger,
		AQIndoorAvailable:            aqIndoorAvailable,
		AQOutdoorAvailable:           aqOutdoorAvailable,
		AQIndoorValue:                aqIndoorValue,
		AQOutdoorValue:               aqOutdoorValue,
		AQOutdoorOzonePPB:            aqOutdoorOzone,
		AQOutdoorParticlesUGM3:       aqOutdoorParticles,
		AQOutdoorLevel:               aqOutdoorLevel,
		AQIndoorParticlesLevel:       aqIndoorParticlesLevel,
		AQIndoorVOCLevel:             aqIndoorVOCLevel,
		WeatherTodayTempC:            weatherTodayTemp,
		WeatherTodayHumPct:           weatherTodayHum,
		WeatherTodayIcon:             weatherTodayIcon,
		WeatherDay1TempC:             weatherDay1Temp,
		WeatherDay1HumPct:            weatherDay1Hum,
		WeatherDay1Icon:              weatherDay1Icon,
		WeatherDay2TempC:             weatherDay2Temp,
		WeatherDay2HumPct:            weatherDay2Hum,
		WeatherDay2Icon:              weatherDay2Icon,
		WeatherDay3TempC:             weatherDay3Temp,
		WeatherDay3HumPct:            weatherDay3Hum,
		WeatherDay3Icon:              weatherDay3Icon,
		WeatherDay4TempC:             weatherDay4Temp,
		WeatherDay4HumPct:            weatherDay4Hum,
		WeatherDay4Icon:              weatherDay4Icon,
		WeatherDay5TempC:             weatherDay5Temp,
		WeatherDay5HumPct:            weatherDay5Hum,
		WeatherDay5Icon:              weatherDay5Icon,
		OutdoorCoolStages:            outdoorCoolStages,
		OutdoorHeatStages:            outdoorHeatStages,
		CapEmergencyHeat:             capEmergencyHeat,
		CapCompressorHeat:            capCompressorHeat,
		CapCool:                      capCool,
		CapDehumidification:          capDehum,
		CapElectricHeat:              capElectricHeat,
		CapGasHeat:                   capGasHeat,
		CapHeat:                      capHeat,
		CapHumidification:            capHumidification,
		CapVentilation:               capVentilation,
		ModeEmergencyHeatAvailable:   modeEmHeatAvailable,
		Faults:                       faults,
		Raw:                          raw.Payload,
	}, nil
}

func decodeOutdoorTemp(parsed map[string]any) float64 {
	raw := floatOrNaN(parsed, "ctOutdoorAirTemperature")
	if !math.IsNaN(raw) {
		return outdoorTempFromRaw(raw)
	}
	return floatOrNaN(parsed, "tempOutdoor")
}

func decodeOutdoorUnitTemp(parsed map[string]any) float64 {
	raw := floatOrNaN(parsed, "ctOutdoorDefrostSensorTemperature")
	if !math.IsNaN(raw) {
		return outdoorTempFromRaw(raw)
	}
	return outdoorTempFromRaw(floatOrNaN(parsed, "ctOutdoorSuctionTemperature"))
}

func outdoorTempFromRaw(raw float64) float64 {
	fahrenheit := raw / 10
	return (fahrenheit - 32) * 5 / 9
}

func halfPercent(value float64) float64 {
	if math.IsNaN(value) {
		return value
	}
	return value / 2
}

func floatOrNaN(parsed map[string]any, key string) float64 {
	value, ok := parsed[key]
	if !ok || value == nil {
		return math.NaN()
	}

	switch v := value.(type) {
	case jsonNumber:
		f, err := v.Float64()
		if err != nil {
			return math.NaN()
		}
		return sanitizeSentinel(f)
	case float64:
		return sanitizeSentinel(v)
	case int:
		return sanitizeSentinel(float64(v))
	case int64:
		return sanitizeSentinel(float64(v))
	case int32:
		return sanitizeSentinel(float64(v))
	case uint64:
		return sanitizeSentinel(float64(v))
	case uint32:
		return sanitizeSentinel(float64(v))
	case uint:
		return sanitizeSentinel(float64(v))
	case string:
		return math.NaN()
	default:
		return math.NaN()
	}
}

func sanitizeSentinel(value float64) float64 {
	if value == sentinelNotInstalled || value == sentinelInvalid16 || value == sentinelInvalidSigned || value == 4294967295 {
		return math.NaN()
	}
	return value
}

func intFromMap(parsed map[string]any, key string) int {
	value, ok := parsed[key]
	if !ok || value == nil {
		return -1
	}

	switch v := value.(type) {
	case jsonNumber:
		i, err := v.Int64()
		if err != nil {
			return -1
		}
		return int(i)
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case uint64:
		return int(v)
	default:
		return -1
	}
}

func stringFromMap(parsed map[string]any, key string) string {
	value, ok := parsed[key]
	if !ok || value == nil {
		return ""
	}

	switch v := value.(type) {
	case string:
		return v
	default:
		return ""
	}
}

func decodeEquipmentStatus(value int) string {
	switch value {
	case 1:
		return "cooling"
	case 2:
		return "overcool_dehumidify"
	case 3:
		return "heating"
	case 4:
		return "fan_only"
	case 5:
		return "idle"
	default:
		return "unknown"
	}
}

func decodeMode(value int) string {
	switch value {
	case 0:
		return "off"
	case 1:
		return "heat"
	case 2:
		return "cool"
	case 3:
		return "auto"
	case 4:
		return "emergency_heat"
	default:
		return "unknown"
	}
}

func boolFromMap(parsed map[string]any, key string) bool {
	value, ok := parsed[key]
	if !ok || value == nil {
		return false
	}

	switch v := value.(type) {
	case bool:
		return v
	case jsonNumber:
		i, err := v.Int64()
		if err != nil {
			return false
		}
		return i == 1
	case float64:
		return v == 1
	case int:
		return v == 1
	case int64:
		return v == 1
	default:
		return false
	}
}

func timeUnitsToMinutes(value int) int {
	if value < 0 || value == sentinelNotInstalled || value == sentinelInvalid16 || value == sentinelInvalidSigned || value == 4294967295 {
		return -1
	}
	return value * 15
}

func decodeFaults(parsed map[string]any) []model.Fault {
	const maxFaults = 25
	faults := make([]model.Fault, 0, maxFaults)

	for i := 1; i <= maxFaults; i++ {
		prefix := "fault" + itoa(i)
		code := sanitizeInt(intFromMap(parsed, prefix+"Code"))
		if code <= 0 || code == sentinelNotInstalled {
			continue
		}

		fault := model.Fault{
			Code:       code,
			Level:      sanitizeFaultPart(intFromMap(parsed, prefix+"Level")),
			Equipment:  sanitizeFaultPart(intFromMap(parsed, prefix+"Equipment")),
			ZoneNum:    sanitizeFaultPart(intFromMap(parsed, prefix+"ZoneNum")),
			SensorNum:  sanitizeFaultPart(intFromMap(parsed, prefix+"SensorNum")),
			OccurredAt: faultTimeFromMap(parsed, prefix+"Date"),
		}
		faults = append(faults, fault)
	}

	return faults
}

func sanitizeFaultPart(value int) int {
	if value == sentinelNotInstalled || value == sentinelInvalid16 || value == sentinelInvalidSigned || value == 4294967295 || value == -1 {
		return 0
	}
	return value
}

func faultTimeFromMap(parsed map[string]any, key string) time.Time {
	raw := intFromMap(parsed, key)
	if raw <= 0 || raw == sentinelNotInstalled || raw == sentinelInvalid16 || raw == sentinelInvalidSigned {
		return time.Time{}
	}
	return time.Unix(int64(raw), 0).UTC()
}

func sanitizeInt(value int) int {
	if value == sentinelNotInstalled || value == sentinelInvalid16 || value == sentinelInvalidSigned || value == -1 {
		return -1
	}
	return value
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}

	buf := [12]byte{}
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[i:])
}

// jsonNumber keeps the dependency on encoding/json in a small surface area.
type jsonNumber interface {
	Float64() (float64, error)
	Int64() (int64, error)
}
