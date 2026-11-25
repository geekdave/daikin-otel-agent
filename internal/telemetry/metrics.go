package telemetry

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/config"
	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/normalizer"

	prometheus "github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	promexporter "go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
)

// Metrics owns OTel metric instruments and snapshot state.
type Metrics struct {
	mu           sync.RWMutex
	latest       model.Snapshot
	maxAge       time.Duration
	now          func() time.Time
	lastPollOK   bool
	extra        map[string]metric.Float64ObservableGauge
	pollAttempts metric.Int64Counter

	pollSuccess metric.Int64Counter
	pollFailure metric.Int64Counter

	indoorTemp            metric.Float64ObservableGauge
	indoorHumidity        metric.Float64ObservableGauge
	outdoorTemp           metric.Float64ObservableGauge
	outdoorUnitTemp       metric.Float64ObservableGauge
	outdoorHumidity       metric.Float64ObservableGauge
	heatSetpoint          metric.Float64ObservableGauge
	coolSetpoint          metric.Float64ObservableGauge
	heatSetpointAway      metric.Float64ObservableGauge
	coolSetpointAway      metric.Float64ObservableGauge
	heatSetpointSchedule  metric.Float64ObservableGauge
	coolSetpointSchedule  metric.Float64ObservableGauge
	fanRequested          metric.Float64ObservableGauge
	fanActual             metric.Float64ObservableGauge
	compressorRPS         metric.Float64ObservableGauge
	outdoorFanRPM         metric.Float64ObservableGauge
	outdoorPower          metric.Float64ObservableGauge
	indoorPowerRaw        metric.Float64ObservableGauge
	systemRunning         metric.Float64ObservableGauge
	faultActive           metric.Float64ObservableGauge
	faultCount            metric.Float64ObservableGauge
	heatDemandRequested   metric.Float64ObservableGauge
	heatDemandActual      metric.Float64ObservableGauge
	coolDemandRequested   metric.Float64ObservableGauge
	coolDemandActual      metric.Float64ObservableGauge
	humidifySetpoint      metric.Float64ObservableGauge
	dehumidifySetpoint    metric.Float64ObservableGauge
	airHandlerCFM         metric.Float64ObservableGauge
	blowerCFM             metric.Float64ObservableGauge
	scheduleEnabled       metric.Float64ObservableGauge
	scheduleOverride      metric.Float64ObservableGauge
	scheduleOverrideMins  metric.Float64ObservableGauge
	geofencingEnabled     metric.Float64ObservableGauge
	geofencingActive      metric.Float64ObservableGauge
	nightModeEnabled      metric.Float64ObservableGauge
	nightModeActive       metric.Float64ObservableGauge
	nightModeStartMins    metric.Float64ObservableGauge
	nightModeStopMins     metric.Float64ObservableGauge
	fanCirculateMode      metric.Float64ObservableGauge
	fanCirculateActive    metric.Float64ObservableGauge
	fanCirculateDuration  metric.Float64ObservableGauge
	fanCirculateStartMins metric.Float64ObservableGauge
	fanCirculateStopMins  metric.Float64ObservableGauge
	fanCirculateSpeed     metric.Float64ObservableGauge
	aqIndoor              metric.Float64ObservableGauge
	aqOutdoor             metric.Float64ObservableGauge
	aqOutdoorOzone        metric.Float64ObservableGauge
	aqOutdoorParticles    metric.Float64ObservableGauge
	weatherTodayTemp      metric.Float64ObservableGauge
	weatherTodayHumidity  metric.Float64ObservableGauge
	equipmentStatusCode   metric.Float64ObservableGauge
	operatingModeCode     metric.Float64ObservableGauge
	outdoorModeCode       metric.Float64ObservableGauge
	ifcOperatingModeCode  metric.Float64ObservableGauge
}

// NewMetrics initializes the OTel meter provider and instruments.
func NewMetrics(ctx context.Context, cfg config.Config) (*Metrics, func(context.Context) error, http.Handler, error) {
	res, err := newResource(ctx, cfg)
	if err != nil {
		return nil, nil, nil, err
	}

	var promHandler http.Handler
	readers := []sdkmetric.Reader{}

	otlpExporter, err := newOTLPMetricExporter(ctx, cfg)
	if err != nil {
		return nil, nil, nil, err
	}
	readers = append(readers, sdkmetric.NewPeriodicReader(otlpExporter, sdkmetric.WithInterval(30*time.Second)))

	if cfg.PrometheusAddr != "" {
		registry := prometheus.NewRegistry()
		promExporter, err := promexporter.New(promexporter.WithRegisterer(registry))
		if err != nil {
			return nil, nil, nil, err
		}
		readers = append(readers, promExporter)
		promHandler = promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	}

	options := []sdkmetric.Option{sdkmetric.WithResource(res)}
	for _, reader := range readers {
		options = append(options, sdkmetric.WithReader(reader))
	}
	provider := sdkmetric.NewMeterProvider(options...)
	otel.SetMeterProvider(provider)

	meter := provider.Meter("daikin-agent")
	maxAge := cfg.MaxSnapshotAge
	if maxAge <= 0 {
		interval := cfg.PollInterval
		if interval <= 0 {
			interval = 180 * time.Second
		}
		maxAge = 2 * interval
	}
	metrics := &Metrics{maxAge: maxAge, now: time.Now, extra: map[string]metric.Float64ObservableGauge{}}
	if err := metrics.initInstruments(meter); err != nil {
		_ = provider.Shutdown(ctx)
		return nil, nil, nil, err
	}

	if err := metrics.registerCallback(meter); err != nil {
		_ = provider.Shutdown(ctx)
		return nil, nil, nil, err
	}

	shutdown := func(ctx context.Context) error {
		return provider.Shutdown(ctx)
	}

	return metrics, shutdown, promHandler, nil
}

// RecordSnapshot updates the latest snapshot for asynchronous gauges.
func (m *Metrics) RecordSnapshot(snapshot model.Snapshot) {
	m.mu.Lock()
	m.latest = snapshot
	m.mu.Unlock()
}

// RecordPollSuccess increments the poll success counter.
func (m *Metrics) RecordPollSuccess(ctx context.Context) {
	m.mu.Lock()
	m.lastPollOK = true
	m.mu.Unlock()
	m.pollSuccess.Add(ctx, 1)
}

// RecordPollFailure increments the poll failure counter.
func (m *Metrics) RecordPollFailure(ctx context.Context) {
	m.mu.Lock()
	m.lastPollOK = false
	m.mu.Unlock()
	m.pollFailure.Add(ctx, 1)
}

func (m *Metrics) initInstruments(meter metric.Meter) error {
	var err error
	m.pollAttempts, err = meter.Int64Counter("hvac.poll.attempt.failure")
	if err != nil {
		return err
	}
	for _, f := range normalizer.Fields {
		g, e := meter.Float64ObservableGauge(f.Metric, metric.WithUnit(f.Unit), metric.WithDescription("Daikin "+f.Key+" ("+f.Encoding+")"))
		if e != nil {
			return e
		}
		m.extra[f.Metric] = g
	}
	for name, unit := range map[string]string{"hvac.poll.last.success.timestamp": "s", "hvac.snapshot.age": "s", "hvac.collection.healthy": "", "hvac.snapshot.fresh": "", "hvac.fault.status.known": "", "hvac.fault.history.count": "", "hvac.fault.history.last.timestamp": "s"} {
		g, e := meter.Float64ObservableGauge(name, metric.WithUnit(unit))
		if e != nil {
			return e
		}
		m.extra[name] = g
	}

	m.pollSuccess, err = meter.Int64Counter("hvac.poll.success", metric.WithDescription("Successful poll count"))
	if err != nil {
		return err
	}
	m.pollFailure, err = meter.Int64Counter("hvac.poll.failure", metric.WithDescription("Failed poll count"))
	if err != nil {
		return err
	}

	m.indoorTemp, err = meter.Float64ObservableGauge("hvac.indoor.temperature", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.indoorHumidity, err = meter.Float64ObservableGauge("hvac.indoor.humidity", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.outdoorTemp, err = meter.Float64ObservableGauge("hvac.outdoor.temperature", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.outdoorUnitTemp, err = meter.Float64ObservableGauge("hvac.outdoor.unit.temperature", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.outdoorHumidity, err = meter.Float64ObservableGauge("hvac.outdoor.humidity", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.heatSetpoint, err = meter.Float64ObservableGauge("hvac.setpoint.heat", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.coolSetpoint, err = meter.Float64ObservableGauge("hvac.setpoint.cool", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.heatSetpointAway, err = meter.Float64ObservableGauge("hvac.setpoint.heat.away", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.coolSetpointAway, err = meter.Float64ObservableGauge("hvac.setpoint.cool.away", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.heatSetpointSchedule, err = meter.Float64ObservableGauge("hvac.setpoint.heat.schedule", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.coolSetpointSchedule, err = meter.Float64ObservableGauge("hvac.setpoint.cool.schedule", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.fanRequested, err = meter.Float64ObservableGauge("hvac.fan.requested", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.fanActual, err = meter.Float64ObservableGauge("hvac.fan.actual", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.compressorRPS, err = meter.Float64ObservableGauge("hvac.compressor.rps", metric.WithUnit("rps"))
	if err != nil {
		return err
	}
	m.outdoorFanRPM, err = meter.Float64ObservableGauge("hvac.fan.outdoor.rpm", metric.WithUnit("rpm"))
	if err != nil {
		return err
	}
	m.outdoorPower, err = meter.Float64ObservableGauge("hvac.power.outdoor", metric.WithUnit("W"))
	if err != nil {
		return err
	}
	m.indoorPowerRaw, err = meter.Float64ObservableGauge("hvac.power.indoor.raw")
	if err != nil {
		return err
	}
	m.systemRunning, err = meter.Float64ObservableGauge("hvac.system.running")
	if err != nil {
		return err
	}
	m.faultActive, err = meter.Float64ObservableGauge("hvac.fault.active")
	if err != nil {
		return err
	}
	m.faultCount, err = meter.Float64ObservableGauge("hvac.fault.count")
	if err != nil {
		return err
	}
	m.heatDemandRequested, err = meter.Float64ObservableGauge("hvac.heat.demand.requested", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.heatDemandActual, err = meter.Float64ObservableGauge("hvac.heat.demand.actual", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.coolDemandRequested, err = meter.Float64ObservableGauge("hvac.cool.demand.requested", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.coolDemandActual, err = meter.Float64ObservableGauge("hvac.cool.demand.actual", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.humidifySetpoint, err = meter.Float64ObservableGauge("hvac.setpoint.humidify", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.dehumidifySetpoint, err = meter.Float64ObservableGauge("hvac.setpoint.dehumidify", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.airHandlerCFM, err = meter.Float64ObservableGauge("hvac.airflow.air.handler", metric.WithUnit("cfm"))
	if err != nil {
		return err
	}
	m.blowerCFM, err = meter.Float64ObservableGauge("hvac.airflow.blower", metric.WithUnit("cfm"))
	if err != nil {
		return err
	}
	m.scheduleEnabled, err = meter.Float64ObservableGauge("hvac.schedule.enabled")
	if err != nil {
		return err
	}
	m.scheduleOverride, err = meter.Float64ObservableGauge("hvac.schedule.override")
	if err != nil {
		return err
	}
	m.scheduleOverrideMins, err = meter.Float64ObservableGauge("hvac.schedule.override.duration", metric.WithUnit("min"))
	if err != nil {
		return err
	}
	m.geofencingEnabled, err = meter.Float64ObservableGauge("hvac.geofencing.enabled")
	if err != nil {
		return err
	}
	m.geofencingActive, err = meter.Float64ObservableGauge("hvac.geofencing.active")
	if err != nil {
		return err
	}
	m.nightModeEnabled, err = meter.Float64ObservableGauge("hvac.night.mode.enabled")
	if err != nil {
		return err
	}
	m.nightModeActive, err = meter.Float64ObservableGauge("hvac.night.mode.active")
	if err != nil {
		return err
	}
	m.nightModeStartMins, err = meter.Float64ObservableGauge("hvac.night.mode.start", metric.WithUnit("min"))
	if err != nil {
		return err
	}
	m.nightModeStopMins, err = meter.Float64ObservableGauge("hvac.night.mode.stop", metric.WithUnit("min"))
	if err != nil {
		return err
	}
	m.fanCirculateMode, err = meter.Float64ObservableGauge("hvac.fan.circulate.mode")
	if err != nil {
		return err
	}
	m.fanCirculateActive, err = meter.Float64ObservableGauge("hvac.fan.circulate.active")
	if err != nil {
		return err
	}
	m.fanCirculateDuration, err = meter.Float64ObservableGauge("hvac.fan.circulate.duration")
	if err != nil {
		return err
	}
	m.fanCirculateStartMins, err = meter.Float64ObservableGauge("hvac.fan.circulate.start", metric.WithUnit("min"))
	if err != nil {
		return err
	}
	m.fanCirculateStopMins, err = meter.Float64ObservableGauge("hvac.fan.circulate.stop", metric.WithUnit("min"))
	if err != nil {
		return err
	}
	m.fanCirculateSpeed, err = meter.Float64ObservableGauge("hvac.fan.circulate.speed")
	if err != nil {
		return err
	}
	m.aqIndoor, err = meter.Float64ObservableGauge("hvac.air.quality.indoor")
	if err != nil {
		return err
	}
	m.aqOutdoor, err = meter.Float64ObservableGauge("hvac.air.quality.outdoor.index")
	if err != nil {
		return err
	}
	m.aqOutdoorOzone, err = meter.Float64ObservableGauge("hvac.air.quality.outdoor.ozone.ppb")
	if err != nil {
		return err
	}
	m.aqOutdoorParticles, err = meter.Float64ObservableGauge("hvac.air.quality.outdoor.particles.ug.per.m3")
	if err != nil {
		return err
	}
	m.weatherTodayTemp, err = meter.Float64ObservableGauge("hvac.weather.today.temperature", metric.WithUnit("C"))
	if err != nil {
		return err
	}
	m.weatherTodayHumidity, err = meter.Float64ObservableGauge("hvac.weather.today.humidity", metric.WithUnit("%"))
	if err != nil {
		return err
	}
	m.equipmentStatusCode, err = meter.Float64ObservableGauge("hvac.equipment.status.code")
	if err != nil {
		return err
	}
	m.operatingModeCode, err = meter.Float64ObservableGauge("hvac.system.mode.code")
	if err != nil {
		return err
	}
	m.outdoorModeCode, err = meter.Float64ObservableGauge("hvac.outdoor.mode.code")
	if err != nil {
		return err
	}
	m.ifcOperatingModeCode, err = meter.Float64ObservableGauge("hvac.ifc.operating.mode.code")
	if err != nil {
		return err
	}

	return nil
}

func (m *Metrics) registerCallback(meter metric.Meter) error {
	instruments := []metric.Observable{
		m.indoorTemp,
		m.indoorHumidity,
		m.outdoorTemp,
		m.outdoorUnitTemp,
		m.outdoorHumidity,
		m.heatSetpoint,
		m.coolSetpoint,
		m.heatSetpointAway,
		m.coolSetpointAway,
		m.heatSetpointSchedule,
		m.coolSetpointSchedule,
		m.fanRequested,
		m.fanActual,
		m.compressorRPS,
		m.outdoorFanRPM,
		m.outdoorPower,
		m.indoorPowerRaw,
		m.systemRunning,
		m.faultActive,
		m.faultCount,
		m.heatDemandRequested,
		m.heatDemandActual,
		m.coolDemandRequested,
		m.coolDemandActual,
		m.humidifySetpoint,
		m.dehumidifySetpoint,
		m.airHandlerCFM,
		m.blowerCFM,
		m.scheduleEnabled,
		m.scheduleOverride,
		m.scheduleOverrideMins,
		m.geofencingEnabled,
		m.geofencingActive,
		m.nightModeEnabled,
		m.nightModeActive,
		m.nightModeStartMins,
		m.nightModeStopMins,
		m.fanCirculateMode,
		m.fanCirculateActive,
		m.fanCirculateDuration,
		m.fanCirculateStartMins,
		m.fanCirculateStopMins,
		m.fanCirculateSpeed,
		m.aqIndoor,
		m.aqOutdoor,
		m.aqOutdoorOzone,
		m.aqOutdoorParticles,
		m.weatherTodayTemp,
		m.weatherTodayHumidity,
		m.equipmentStatusCode,
		m.operatingModeCode,
		m.outdoorModeCode,
		m.ifcOperatingModeCode,
	}
	for _, g := range m.extra {
		instruments = append(instruments, g)
	}
	_, err := meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		m.mu.RLock()
		snapshot := m.latest
		lastPollOK := m.lastPollOK
		m.mu.RUnlock()
		age := m.now().Sub(snapshot.Timestamp).Seconds()
		fresh := !snapshot.Timestamp.IsZero() && age >= 0 && age <= m.maxAge.Seconds()
		o.ObserveFloat64(m.extra["hvac.collection.healthy"], boolToFloat(fresh && lastPollOK))
		o.ObserveFloat64(m.extra["hvac.snapshot.fresh"], boolToFloat(fresh))
		if !snapshot.Timestamp.IsZero() {
			o.ObserveFloat64(m.extra["hvac.poll.last.success.timestamp"], float64(snapshot.Timestamp.Unix()))
			o.ObserveFloat64(m.extra["hvac.snapshot.age"], math.Max(0, age))
		}
		if !fresh {
			return nil
		}
		for name, v := range snapshot.Measurements {
			if g, ok := m.extra[name]; ok {
				observeFloat(o, g, v)
			}
		}
		o.ObserveFloat64(m.extra["hvac.fault.status.known"], boolToFloat(snapshot.FaultStatusKnown))
		o.ObserveFloat64(m.extra["hvac.fault.history.count"], float64(len(snapshot.Faults)))
		var last time.Time
		for _, f := range snapshot.Faults {
			if f.OccurredAt.After(last) {
				last = f.OccurredAt
			}
		}
		if !last.IsZero() {
			o.ObserveFloat64(m.extra["hvac.fault.history.last.timestamp"], float64(last.Unix()))
		}

		if snapshot.Timestamp.IsZero() {
			return nil
		}

		observeFloat(o, m.indoorTemp, snapshot.IndoorTempC)
		observeFloat(o, m.indoorHumidity, snapshot.IndoorHumPct)
		observeFloat(o, m.outdoorTemp, snapshot.OutdoorTempC)
		observeFloat(o, m.outdoorUnitTemp, snapshot.OutdoorUnitTempC)
		observeFloat(o, m.outdoorHumidity, snapshot.OutdoorHumPct)
		observeFloat(o, m.heatSetpoint, snapshot.HeatSetpointC)
		observeFloat(o, m.coolSetpoint, snapshot.CoolSetpointC)
		observeFloat(o, m.heatSetpointAway, snapshot.HeatSetpointAwayC)
		observeFloat(o, m.coolSetpointAway, snapshot.CoolSetpointAwayC)
		observeFloat(o, m.heatSetpointSchedule, snapshot.HeatSetpointScheduleC)
		observeFloat(o, m.coolSetpointSchedule, snapshot.CoolSetpointScheduleC)
		observeFloat(o, m.fanRequested, snapshot.FanRequestedPct)
		observeFloat(o, m.fanActual, snapshot.IFCFanActualPct)
		observeFloat(o, m.compressorRPS, snapshot.CompressorRPS)
		observeFloat(o, m.outdoorFanRPM, snapshot.OutdoorFanRPM)
		observeFloat(o, m.outdoorPower, snapshot.OutdoorPowerW)
		observeFloat(o, m.indoorPowerRaw, snapshot.IndoorPowerRaw)
		observeFloat(o, m.heatDemandRequested, snapshot.IFCHeatRequestedPct)
		observeFloat(o, m.heatDemandActual, snapshot.IFCHeatActualPct)
		observeFloat(o, m.coolDemandRequested, snapshot.IFCCoolRequestedPct)
		observeFloat(o, m.coolDemandActual, snapshot.IFCCoolActualPct)
		observeFloat(o, m.humidifySetpoint, snapshot.HumiditySetpointPct)
		observeFloat(o, m.dehumidifySetpoint, snapshot.DehumidifySetpointPct)
		observeFloat(o, m.airHandlerCFM, snapshot.AHIndoorAirflowCFM)
		observeFloat(o, m.blowerCFM, snapshot.IFCIndoorBlowerAirflowCFM)

		running := 0.0
		switch snapshot.EquipmentStatus {
		case "cooling", "overcool_dehumidify", "heating", "fan_only":
			running = 1.0
		}
		o.ObserveFloat64(m.systemRunning, running)

		faultActive := 0.0
		if len(snapshot.CurrentFaults) > 0 {
			faultActive = 1.0
		}
		if snapshot.FaultStatusKnown {
			o.ObserveFloat64(m.faultActive, faultActive)
			o.ObserveFloat64(m.faultCount, float64(len(snapshot.CurrentFaults)))
		}

		o.ObserveFloat64(m.scheduleEnabled, boolToFloat(snapshot.ScheduleEnabled))
		observeInt(o, m.scheduleOverride, snapshot.ScheduleOverride)
		observeInt(o, m.scheduleOverrideMins, snapshot.ScheduleOverrideDurationMins)
		o.ObserveFloat64(m.geofencingEnabled, boolToFloat(snapshot.GeofencingEnabled))
		o.ObserveFloat64(m.geofencingActive, boolToFloat(snapshot.GeofencingAway))
		o.ObserveFloat64(m.nightModeEnabled, boolToFloat(snapshot.NightModeEnabled))
		o.ObserveFloat64(m.nightModeActive, boolToFloat(snapshot.NightModeActive))
		observeInt(o, m.nightModeStartMins, snapshot.NightModeStartMins)
		observeInt(o, m.nightModeStopMins, snapshot.NightModeStopMins)
		observeInt(o, m.fanCirculateMode, snapshot.FanCirculateMode)
		o.ObserveFloat64(m.fanCirculateActive, boolToFloat(snapshot.FanCirculateActive))
		observeInt(o, m.fanCirculateDuration, snapshot.FanCirculateDuration)
		observeInt(o, m.fanCirculateStartMins, snapshot.FanCirculateStartMins)
		observeInt(o, m.fanCirculateStopMins, snapshot.FanCirculateStopMins)
		observeInt(o, m.fanCirculateSpeed, snapshot.FanCirculateSpeed)

		if snapshot.AQIndoorAvailable {
			observeFloat(o, m.aqIndoor, snapshot.AQIndoorValue)
		}
		if snapshot.AQOutdoorAvailable {
			observeFloat(o, m.aqOutdoor, snapshot.AQOutdoorValue)
		}
		if snapshot.AQOutdoorAvailable {
			observeFloat(o, m.aqOutdoorOzone, snapshot.AQOutdoorOzonePPB)
			observeFloat(o, m.aqOutdoorParticles, snapshot.AQOutdoorParticlesUGM3)
		}
		observeFloat(o, m.weatherTodayTemp, snapshot.WeatherTodayTempC)
		observeFloat(o, m.weatherTodayHumidity, snapshot.WeatherTodayHumPct)

		observeInt(o, m.equipmentStatusCode, equipmentStatusToCode(snapshot.EquipmentStatus))
		observeInt(o, m.operatingModeCode, operatingModeToCode(snapshot.Mode))
		observeInt(o, m.outdoorModeCode, outdoorModeToCode(snapshot.OutdoorMode))
		observeInt(o, m.ifcOperatingModeCode, ifcOperatingModeToCode(snapshot.IFCOperatingHeatCoolMode))

		return nil
	},
		instruments...,
	)
	return err
}

func observeFloat(observer metric.Observer, instrument metric.Float64ObservableGauge, value float64) {
	if !math.IsNaN(value) && !math.IsInf(value, 0) {
		observer.ObserveFloat64(instrument, value)
	}
}

func observeInt(observer metric.Observer, instrument metric.Float64ObservableGauge, value int) {
	if value < 0 {
		return
	}
	observer.ObserveFloat64(instrument, float64(value))
}

func boolToFloat(value bool) float64 {
	if value {
		return 1
	}
	return 0
}

func equipmentStatusToCode(value string) int {
	switch value {
	case "cooling":
		return 1
	case "overcool_dehumidify":
		return 2
	case "heating":
		return 3
	case "fan_only":
		return 4
	case "idle":
		return 5
	default:
		return -1
	}
}

func operatingModeToCode(value string) int {
	switch value {
	case "off":
		return 0
	case "heat":
		return 1
	case "cool":
		return 2
	case "auto":
		return 3
	case "emergency_heat":
		return 4
	default:
		return -1
	}
}

func outdoorModeToCode(value string) int {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "HEATING STARTUP":
		return 1
	case "HEATING":
		return 2
	case "DEFROST":
		return 3
	case "STOP":
		return 4
	case "COOLING":
		return 5
	default:
		return -1
	}
}

func ifcOperatingModeToCode(value string) int {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "IDLE":
		return 6
	case "FAN HEAT":
		return 1
	case "FAN":
		return 2
	case "AUX HEAT":
		return 3
	case "EMER HEAT":
		return 4
	case "FAN COOL":
		return 5
	default:
		if strings.TrimSpace(value) == "" {
			return -1
		}
		return 0
	}
}

func newResource(ctx context.Context, cfg config.Config) (*resource.Resource, error) {
	attrs := []attribute.KeyValue{
		attribute.String("service.name", "daikin-agent"),
		attribute.String("device.manufacturer", "daikin"),
		attribute.String("device.id", cfg.DeviceID),
		attribute.String("location", cfg.Location),
	}
	if strings.TrimSpace(cfg.DeviceModel) != "" {
		attrs = append(attrs, attribute.String("device.model", cfg.DeviceModel))
	}

	res, err := resource.New(ctx, resource.WithAttributes(attrs...))
	if err != nil {
		return nil, err
	}
	return res, nil
}

func newOTLPMetricExporter(ctx context.Context, cfg config.Config) (sdkmetric.Exporter, error) {
	protocol := strings.ToLower(strings.TrimSpace(cfg.OTLPProtocol))
	if protocol == "" {
		protocol = "grpc"
	}
	endpoint := strings.TrimSpace(cfg.OTLPEndpoint)
	if endpoint == "" {
		if protocol == "http" || protocol == "http/protobuf" {
			endpoint = "localhost:4318"
		} else {
			endpoint = "localhost:4317"
		}
	}

	switch protocol {
	case "grpc":
		ep, insecure := normalizeEndpoint(endpoint)
		opts := []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpoint(ep)}
		if strings.Contains(endpoint, "://") {
			opts = []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpointURL(endpoint)}
		}
		if insecure {
			opts = append(opts, otlpmetricgrpc.WithInsecure())
		}
		return otlpmetricgrpc.New(ctx, opts...)
	case "http", "http/protobuf":
		ep, insecure := normalizeEndpoint(endpoint)
		opts := []otlpmetrichttp.Option{otlpmetrichttp.WithEndpoint(ep)}
		if strings.Contains(endpoint, "://") {
			opts = []otlpmetrichttp.Option{otlpmetrichttp.WithEndpointURL(endpoint)}
		}
		if insecure {
			opts = append(opts, otlpmetrichttp.WithInsecure())
		}
		return otlpmetrichttp.New(ctx, opts...)
	default:
		return nil, errors.New("unsupported OTLP protocol")
	}
}

func normalizeEndpoint(endpoint string) (string, bool) {
	trimmed := strings.TrimSpace(endpoint)
	if strings.HasPrefix(trimmed, "https://") {
		return strings.TrimPrefix(trimmed, "https://"), false
	}
	if strings.HasPrefix(trimmed, "http://") {
		return strings.TrimPrefix(trimmed, "http://"), true
	}
	return trimmed, true
}

func mathIsNaN(value float64) bool {
	return value != value
}

// RecordAttemptFailure counts attempts separately from unsuccessful logical polls.
func (m *Metrics) RecordAttemptFailure(ctx context.Context) { m.pollAttempts.Add(ctx, 1) }
