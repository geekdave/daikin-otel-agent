# Extended field catalog

Source of truth: `internal/normalizer/fields.go`. Missing, nonfinite, or unavailable values are omitted. Raw metrics retain API encodings, not inferred units. Legacy mappings remain in `normalize.go`; this catalog describes the extended mappings.

| API key | OTLP metric | Unit | Encoding |
| --- | --- | --- | --- |
| `ctOutdoorCoilTemperature` | `hvac.outdoor.coil.temperature` | C | f10 |
| `ctOutdoorSuctionTemperature` | `hvac.outdoor.suction.temperature` | C | f10 |
| `ctOutdoorDischargeTemperature` | `hvac.outdoor.discharge.temperature` | C | f10 |
| `ctOutdoorLiquidTemperature` | `hvac.outdoor.liquid.temperature` | C | f10 |
| `ctOutdoorDefrostSensorTemperature` | `hvac.outdoor.defrost.sensor.temperature` | C | f10 |
| `ctOutdoorRequestedIndoorAirflow` | `hvac.airflow.requested` | cfm | u16 |
| `ctControlAlgorithmHeatDemand` | `hvac.control.heat.demand.raw` | raw/unitless | u8 |
| `ctControlAlgorithmCoolDemand` | `hvac.control.cool.demand.raw` | raw/unitless | u8 |
| `ctControlAlgorithmFanDemand` | `hvac.control.fan.demand.raw` | raw/unitless | u8 |
| `ctOutdoorHeatRequestedDemand` | `hvac.outdoor.heat.demand.raw` | raw/unitless | u8 |
| `ctOutdoorCoolRequestedDemand` | `hvac.outdoor.cool.demand.raw` | raw/unitless | u8 |
| `ctOutdoorCompressorRunTime` | `hvac.compressor.runtime.raw` | raw/unitless | u32 |
| `heatPumpLockoutEnable` | `hvac.lockout.heat.pump.enabled` | raw/unitless | bool |
| `heatPumpLockoutTemp` | `hvac.lockout.heat.pump.temperature` | C | c |
| `auxHeatLockoutEnable` | `hvac.lockout.auxiliary.enabled` | raw/unitless | bool |
| `auxHeatLockoutTemp` | `hvac.lockout.auxiliary.temperature` | C | c |
| `AuxHeaterLockoutStatus` | `hvac.lockout.auxiliary.active` | raw/unitless | bool |
| `AuxHeaterHeatPumpLockoutStatus` | `hvac.lockout.heat.pump.active` | raw/unitless | bool |
| `oneCleanFanActive` | `hvac.oneclean.active` | raw/unitless | bool |
| `oneCleanFanDuration` | `hvac.oneclean.duration` | h | u8 |
| `oneCleanFanSpeed` | `hvac.oneclean.speed` | raw/unitless | u8 |
| `ctCompressorCurrent` | `hvac.compressor.current.raw` | raw/unitless | u16 |
| `ctODFanMotorCurrent` | `hvac.fan.outdoor.current.raw` | raw/unitless | u16 |
| `ctOutdoorSuctionPressure` | `hvac.outdoor.suction.pressure.raw` | raw/unitless | i16 |
| `ctEEVCoilEEVOpenRate` | `hvac.eev.opening.raw` | raw/unitless | u8 |
| `ctEEVCoilSuperHeatValue` | `hvac.eev.superheat.raw` | raw/unitless | i16 |
| `ctEEVCoilSubCoolValue` | `hvac.eev.subcool.raw` | raw/unitless | i16 |
| `ctSystemCapGasHeat` | `hvac.capability.gas.heat` | raw/unitless | bool |
| `ctSystemCapCompressorHeat` | `hvac.capability.heat.pump` | raw/unitless | bool |
| `ctSystemCapCool` | `hvac.capability.cooling` | raw/unitless | bool |
| `ctSystemCapElectricHeat` | `hvac.capability.electric.heat` | raw/unitless | bool |
| `ctSystemCapHumidification` | `hvac.capability.humidification` | raw/unitless | bool |
| `aqIndoorAvailable` | `hvac.capability.indoor.air.quality` | raw/unitless | bool |
| `aqOutdoorAvailable` | `hvac.capability.outdoor.air.quality` | raw/unitless | bool |
| `ctIFCCriticalFault` | `hvac.fault.furnace.critical.code` | raw/unitless | u8 |
| `ctIFCMinorFault` | `hvac.fault.furnace.minor.code` | raw/unitless | u8 |
| `ctAHCriticalFault` | `hvac.fault.air_handler.critical.code` | raw/unitless | u8 |
| `ctAHMinorFault` | `hvac.fault.air_handler.minor.code` | raw/unitless | u8 |
| `ctOutdoorCriticalFault` | `hvac.fault.outdoor.critical.code` | raw/unitless | u8 |
| `ctOutdoorMinorFault` | `hvac.fault.outdoor.minor.code` | raw/unitless | u8 |
| `ctEEVCoilCriticalFault` | `hvac.fault.coil.critical.code` | raw/unitless | u8 |
| `ctEEVCoilMinorFault` | `hvac.fault.coil.minor.code` | raw/unitless | u8 |
| `ctStatCriticalFault` | `hvac.fault.thermostat.critical.code` | raw/unitless | u8 |
| `ctStatMinorFault` | `hvac.fault.thermostat.minor.code` | raw/unitless | u8 |
| `ctIFCAUXAlarm` | `hvac.furnace.aux.alarm.raw` | raw/unitless | u8 |
| `ctAHAuxAlarmStatus` | `hvac.air.handler.aux.alarm.raw` | raw/unitless | u8 |

Encodings: f10 = tenths Fahrenheit converted to Celsius, c = Celsius, bool = known true/false or 0/1, u8/u16/u32 = integer-width sentinel handling, i16 = signed sensor sentinel handling. f10 conservatively preserves the legacy 255-unavailable rule; u32 omits 4294967295. Current fault codes are numeric code values, not event counts. AUX alarm semantics and equipment wiring are unverified. Runtime remains raw until unit/reset behavior is established.
