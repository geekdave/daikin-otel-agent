# Daikin OTel Agent --- Engineering Specification

> Historical design notes. README.md and docs/fields.md describe the current implementation; structured OTel logs and traces below are proposals, not implemented features.

## 1. Purpose

Build a small, reliable agent that:

1.  Polls a Daikin One thermostat / heat-pump system via the Daikin
    Integrator API
2.  Decodes proprietary fields into meaningful HVAC telemetry
3.  Emits **OpenTelemetry-native signals**:
    -   Metrics (for dashboards and alerting)
    -   Logs (for state changes, faults, and raw inspection)
    -   Optional traces (for debugging and performance)
4.  Optionally exposes Prometheus `/metrics` as a compatibility mode

The tool is **not** a Prometheus exporter --- it is an **OTel-native
telemetry agent** for an HVAC system.

------------------------------------------------------------------------

## 2. Architectural Principles

### 2.1 Separate Responsibilities

The agent must be split into 3 layers:

    Poller → Normalizer → Telemetry

No OpenTelemetry code is allowed in the poller or normalizer.

------------------------------------------------------------------------

## 3. Polling Layer

### 3.1 Input

The poller calls:

    GET /deviceData/{DEVICE_ID}
    Authorization: Bearer <token>
    Accept: application/json

Polling interval: - Default: 180 seconds - Must never be less than 120
seconds

------------------------------------------------------------------------

### 3.2 Output

The poller produces:

``` go
type RawSnapshot struct {
    Timestamp time.Time
    Payload   json.RawMessage
    Parsed    map[string]any
}
```

Raw JSON stays in process memory for decoding; never publish or log raw payloads. Use the value-redacted schema inspector for diagnostics.

------------------------------------------------------------------------

## 4. Normalization Layer

### 4.1 Sentinel Handling

The following values mean **"not present"** and must be converted to
null:

  Value   Meaning
  ------- -----------------------
  255     Not installed
  65535   Invalid 16-bit
  32767   Invalid signed 16-bit

------------------------------------------------------------------------

### 4.2 Unit Decoding Rules

  Field Type                Rule
  ------------------------- --------------------------
  0--200 values             percent = value / 2
  ctOutdoorAirTemperature   (value/10 °F − 32) × 5/9
  ctOutdoorPower            value × 10 watts
  Time fields               1 unit = 15 minutes

------------------------------------------------------------------------

### 4.3 Enumerations

equipmentStatus:

    1 = cooling
    2 = overcool_dehumidify
    3 = heating
    4 = fan_only
    5 = idle

mode:

    0 = off
    1 = heat
    2 = cool
    3 = auto
    4 = emergency_heat

ctOutdoorMode (string → code):

    1 = HEATING STARTUP
    2 = HEATING
    3 = DEFROST
    4 = STOP
    5 = COOLING
   -1 = unknown

ctIFCOperatingHeatCoolMode (string → code):

    1 = FAN HEAT   (heat pump heating)
    2 = FAN        (fan circulating)
    3 = AUX HEAT   (gas heating)
    4 = EMER HEAT  (gas heating override)
    5 = FAN COOL   (heat pump cooling)
    6 = IDLE
    0 = other non-empty value
    missing values are omitted

------------------------------------------------------------------------

### 4.4 Canonical Snapshot

The struct below is abridged; the implementation
(`internal/model/snapshot.go`) also carries setpoint variants, demand
percentages, airflow, schedule/night-mode/fan-circulate state, air
quality, weather, capability flags, and raw diagnostic fields.

``` go
type Snapshot struct {
    Timestamp time.Time

    IndoorTempC   float64
    IndoorHumPct  float64
    OutdoorTempC  float64
    OutdoorHumPct float64
    OutdoorUnitTempC float64

    HeatSetpointC float64
    CoolSetpointC float64

    EquipmentStatus string
    Mode            string
    OutdoorMode     string

    CompressorRPS float64
    OutdoorFanRPM float64
    FanRequestedPct float64
    FanActualPct    float64

    OutdoorPowerW float64
    IndoorPowerRaw float64

    Faults []Fault
    Raw json.RawMessage
}
```

------------------------------------------------------------------------

## 5. OpenTelemetry Emission

### 5.1 Resource Attributes

    service.name = daikin-agent
    device.manufacturer = daikin
    device.model = <model>
    device.id = <device id>
    location = home

------------------------------------------------------------------------

### 5.2 Metrics

  Metric                                          Unit
  ----------------------------------------------- ----------
  hvac.indoor.temperature                         °C
  hvac.indoor.humidity                            \%
  hvac.outdoor.temperature                        °C
  hvac.outdoor.unit.temperature                   °C
  hvac.outdoor.humidity                           \%
  hvac.setpoint.heat                              °C
  hvac.setpoint.cool                              °C
  hvac.setpoint.heat.away                         °C
  hvac.setpoint.cool.away                         °C
  hvac.setpoint.heat.schedule                     °C
  hvac.setpoint.cool.schedule                     °C
  hvac.setpoint.humidify                          \%
  hvac.setpoint.dehumidify                        \%
  hvac.fan.requested                              \%
  hvac.fan.actual                                 \%
  hvac.heat.demand.requested                      \%
  hvac.heat.demand.actual                         \%
  hvac.cool.demand.requested                      \%
  hvac.cool.demand.actual                         \%
  hvac.airflow.air.handler                        cfm
  hvac.airflow.blower                             cfm
  hvac.compressor.rps                             rps
  hvac.fan.outdoor.rpm                            rpm
  hvac.power.outdoor                              W
  hvac.power.indoor.raw                           unitless
  hvac.system.running                             0/1
  hvac.poll.success                               counter
  hvac.poll.failure                               counter
  hvac.fault.active                               0/1
  hvac.fault.count                                count
  hvac.schedule.enabled                           0/1
  hvac.schedule.override                          0/1
  hvac.schedule.override.duration                 min
  hvac.geofencing.enabled                         0/1
  hvac.geofencing.active                          0/1
  hvac.night.mode.enabled                         0/1
  hvac.night.mode.active                          0/1
  hvac.night.mode.start                           min
  hvac.night.mode.stop                            min
  hvac.fan.circulate.mode                         enum
  hvac.fan.circulate.active                       0/1
  hvac.fan.circulate.duration                     unitless
  hvac.fan.circulate.start                        min
  hvac.fan.circulate.stop                         min
  hvac.fan.circulate.speed                        enum
  hvac.air.quality.indoor                         index
  hvac.air.quality.outdoor.index                  index
  hvac.air.quality.outdoor.ozone.ppb              ppb
  hvac.air.quality.outdoor.particles.ug.per.m3    µg/m³
  hvac.weather.today.temperature                  °C
  hvac.weather.today.humidity                     \%
  hvac.equipment.status.code                      enum (§4.3)
  hvac.system.mode.code                           enum (§4.3)
  hvac.outdoor.mode.code                          enum (§4.3)
  hvac.ifc.operating.mode.code                    enum (§4.3)

Prometheus naming: when scraped or remote-written, dots become
underscores and the OTLP translation appends a unit suffix
(`%` → `_percent`, `W` → `_watts`, `min` → `_minutes`; units without a
mapping such as `C`, `cfm`, `rps`, `rpm` are appended verbatim).
Counters get `_total`. Examples:

    hvac.indoor.temperature  → hvac_indoor_temperature_C
    hvac.night.mode.start    → hvac_night_mode_start_minutes
    hvac.poll.success        → hvac_poll_success_total

------------------------------------------------------------------------

### 5.3 Logs

One structured log per poll plus state-change logs.

------------------------------------------------------------------------

### 5.4 Traces

One span per poll with subspans: - http_fetch - decode - emit_metrics -
emit_logs

------------------------------------------------------------------------

## 6. Prometheus Compatibility Mode

The agent may expose `/metrics` via an OTel Prom exporter. OTLP remains
primary.

------------------------------------------------------------------------

## 7. Configuration

Environment variables:

    DAIKIN_DEVICE_ID       (required)
    DAIKIN_BASE_URL        (required)
    DAIKIN_AUTH_TOKEN      (or DAIKIN_EMAIL + DAIKIN_PASSWORD / DAIKIN_REFRESH_TOKEN)
    DAIKIN_EMAIL
    DAIKIN_PASSWORD
    DAIKIN_REFRESH_TOKEN
    DAIKIN_AUTH_BASE_URL   (defaults to DAIKIN_BASE_URL)
    DAIKIN_DEVICE_MODEL    (resource attribute)
    DAIKIN_LOCATION        (resource attribute, default "home")
    DAIKIN_DISPLAY_UNITS   (console output only: "c" or "f")
    POLL_INTERVAL
    OTEL_EXPORTER_OTLP_ENDPOINT
    OTEL_EXPORTER_OTLP_PROTOCOL
    PROMETHEUS_ADDR        (enables /metrics compatibility endpoint)

------------------------------------------------------------------------

## 8. Non-Goals

The tool will not: - expose raw Daikin fields as metric labels - encode
device IDs into per-measurement labels (device.id is a resource attribute) - act as a controller - implement scheduling
logic

------------------------------------------------------------------------

## 9. Rationale

This design supports metrics, logs, and traces equally, avoids
Prometheus-first traps, and keeps HVAC decoding isolated from telemetry
export.
