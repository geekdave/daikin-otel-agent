package model

import (
	"encoding/json"
	"time"
)

// Snapshot is the canonical decoded view of the HVAC telemetry.
type Snapshot struct {
	Timestamp        time.Time
	Measurements     map[string]float64
	CurrentFaults    []ComponentFault
	FaultStatusKnown bool

	IndoorTempC      float64
	IndoorHumPct     float64
	OutdoorTempC     float64
	OutdoorHumPct    float64
	OutdoorUnitTempC float64

	HeatSetpointC         float64
	CoolSetpointC         float64
	HeatSetpointScheduleC float64
	CoolSetpointScheduleC float64
	HeatSetpointAwayC     float64
	CoolSetpointAwayC     float64

	HumiditySetpointPct   float64
	DehumidifySetpointPct float64

	EquipmentStatus          string
	Mode                     string
	OutdoorMode              string
	IFCOperatingHeatCoolMode string

	CompressorRPS               float64
	OutdoorFanRPM               float64
	FanRequestedPct             float64
	FanActualPct                float64
	AHFanDemandPct              float64
	AHFanRequestedPct           float64
	OutdoorDehumRequestedPct    float64
	IFCCoolRequestedPct         float64
	IFCHeatRequestedPct         float64
	IFCFanActualPct             float64
	IFCCoolActualPct            float64
	IFCHeatActualPct            float64
	AHIndoorAirflowCFM          float64
	IFCIndoorBlowerAirflowCFM   float64
	CompressorCurrentRaw        float64
	ODCompressorDCVoltageRaw    float64
	OutdoorFan2CurrentRaw       float64
	ODFanMotorCurrentRaw        float64
	OutdoorSuctionTempRaw       float64
	EEVCoilSuctionTempRaw       float64
	EEVCoilLiquidTempRaw        float64
	AHSuctionTempRaw            float64
	AHLiquidTempRaw             float64
	AHSuperHeatRaw              float64
	IndoorSuperHeatMovingAvgRaw float64
	EEVCoilSubCoolRaw           float64
	ODSubCoolTempCorrectedRaw   float64
	OutdoorHighPressureRaw      float64
	EEVCoilPressureRaw          float64
	OutdoorDefrostSensorTempRaw float64
	OutdoorDefrostIntervalRaw   float64
	OutdoorForceDefrost         bool
	OutdoorDefrostHeatRaw       float64
	OutdoorHeatMaxRPS           float64
	OutdoorCoolMaxRPS           float64
	OutdoorHeatMaxRPSOffset     float64
	OutdoorCoolMaxRPSOffset     float64
	GasHeatOnDelayRaw           float64
	GasHeatOffDelayRaw          float64
	HeatingRatedPowerRaw        float64
	CoolingRatedPowerRaw        float64
	RatedPowerUpperLimitRaw     float64

	OutdoorPowerW  float64
	IndoorPowerRaw float64

	GeofencingAway               bool
	GeofencingEnabled            bool
	ScheduleEnabled              bool
	ScheduleOverride             int
	ScheduleOverrideDurationMins int

	FanCirculateMode      int
	FanCirculateActive    bool
	FanCirculateSpeed     int
	FanCirculateDuration  int
	FanCirculateStartMins int
	FanCirculateStopMins  int

	NightModeActive          bool
	NightModeEnabled         bool
	NightModeLightBarAllowed bool
	NightModeStartMins       int
	NightModeStopMins        int

	OneCleanFanActive        bool
	OneCleanFanSpeed         int
	OneCleanFanDurationHours int
	OneCleanParticleTrigger  int

	AQIndoorAvailable      bool
	AQOutdoorAvailable     bool
	AQIndoorValue          float64
	AQOutdoorValue         float64
	AQOutdoorOzonePPB      float64
	AQOutdoorParticlesUGM3 float64
	AQOutdoorLevel         int
	AQIndoorParticlesLevel int
	AQIndoorVOCLevel       int

	WeatherTodayTempC  float64
	WeatherTodayHumPct float64
	WeatherTodayIcon   string
	WeatherDay1TempC   float64
	WeatherDay1HumPct  float64
	WeatherDay1Icon    string
	WeatherDay2TempC   float64
	WeatherDay2HumPct  float64
	WeatherDay2Icon    string
	WeatherDay3TempC   float64
	WeatherDay3HumPct  float64
	WeatherDay3Icon    string
	WeatherDay4TempC   float64
	WeatherDay4HumPct  float64
	WeatherDay4Icon    string
	WeatherDay5TempC   float64
	WeatherDay5HumPct  float64
	WeatherDay5Icon    string

	OutdoorCoolStages          int
	OutdoorHeatStages          int
	CapEmergencyHeat           bool
	CapCompressorHeat          bool
	CapCool                    bool
	CapDehumidification        bool
	CapElectricHeat            bool
	CapGasHeat                 bool
	CapHeat                    bool
	CapHumidification          bool
	CapVentilation             bool
	ModeEmergencyHeatAvailable bool

	Faults []Fault
	Raw    json.RawMessage
}
