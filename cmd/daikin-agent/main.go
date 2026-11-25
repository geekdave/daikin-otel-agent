package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/config"
	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/normalizer"
	"github.com/geekdave/daikin-otel-agent/internal/poller"
	"github.com/geekdave/daikin-otel-agent/internal/telemetry"
)

var version = "dev"
var revision = "unknown"
var buildTime = "unknown"

func main() {
	showVersion := flag.Bool("version", false, "print build metadata and exit")
	showDiagnostics := flag.Bool("diagnostics", false, "include diagnostic fields in console output")
	showOldFaults := flag.Bool("show-old-faults", false, "include faults older than 30 days in console output")
	showSettings := flag.Bool("show-settings", false, "include schedule/away/night mode sections in console output")
	flag.Parse()
	if *showVersion {
		fmt.Printf("daikin-agent %s revision=%s built=%s\n", version, revision, buildTime)
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("daikin-agent starting (poll=%s)\n", cfg.PollInterval)
	fmt.Printf("OTLP export enabled; snapshot freshness limit=%s\n", cfg.MaxSnapshotAge)

	tokenSource := poller.NewTokenSource(cfg.AuthBaseURL, cfg.Email, cfg.Password, cfg.RefreshToken, cfg.AuthToken, 20*time.Second)

	client := poller.NewClient(cfg.BaseURL, cfg.DeviceID, tokenSource, 20*time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	metrics, shutdown, promHandler, err := telemetry.NewMetrics(ctx, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdown(shutdownCtx); err != nil {
			log.Printf("metrics shutdown error: %v", err)
		}
	}()

	if promHandler != nil {
		if err := startPrometheusServer(ctx, cfg.PrometheusAddr, promHandler); err != nil {
			fmt.Fprintf(os.Stderr, "metrics listener failed: %v\n", err)
			os.Exit(1)
		}
	}

	runPollingLoop(ctx, client, cfg.PollInterval, cfg.DisplayFahrenheit, *showDiagnostics, *showOldFaults, *showSettings, metrics)
}

func runPollingLoop(ctx context.Context, client *poller.Client, interval time.Duration, displayFahrenheit bool, showDiagnostics bool, showOldFaults bool, showSettings bool, metrics *telemetry.Metrics) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	pollOnce(ctx, client, displayFahrenheit, showDiagnostics, showOldFaults, showSettings, metrics)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("shutdown requested")
			return
		case <-ticker.C:
			pollOnce(ctx, client, displayFahrenheit, showDiagnostics, showOldFaults, showSettings, metrics)
		}
	}
}

func pollOnce(ctx context.Context, client *poller.Client, displayFahrenheit bool, showDiagnostics bool, showOldFaults bool, showSettings bool, metrics *telemetry.Metrics) {
	const maxAttempts = 3
	deadline := time.Now().Add(90 * time.Second)

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		raw, err := client.FetchSnapshot(reqCtx)
		cancel()
		if err != nil {
			lastErr = err
			fmt.Printf("[%s] poll attempt %d/%d failed: %v\n", time.Now().Format(time.RFC3339), attempt, maxAttempts, err)
			if metrics != nil {
				metrics.RecordAttemptFailure(ctx)
			}
			var apiErr *poller.HTTPError
			if errors.As(err, &apiErr) && !apiErr.Temporary() {
				break
			}
			if attempt < maxAttempts {
				delay := retryBackoff(attempt, err)
				if delay+20*time.Second > time.Until(deadline) {
					break
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
			}
			continue
		}

		snapshot, err := normalizer.Normalize(raw)
		if err != nil {
			lastErr = err
			fmt.Printf("[%s] normalize failed: %v\n", time.Now().Format(time.RFC3339), err)
			if metrics != nil {
				metrics.RecordPollFailure(ctx)
			}
			return
		}

		if metrics != nil {
			metrics.RecordSnapshot(snapshot)
			metrics.RecordPollSuccess(ctx)
		}
		printSnapshot(snapshot, displayFahrenheit, showDiagnostics, showOldFaults, showSettings)
		return
	}

	if lastErr != nil {
		if metrics != nil {
			metrics.RecordPollFailure(ctx)
		}
		fmt.Printf("[%s] poll failed after retries: %v\n", time.Now().Format(time.RFC3339), lastErr)
	}
}

func startPrometheusServer(ctx context.Context, addr string, handler http.Handler) error {
	if addr == "" {
		return nil
	}
	mux := http.NewServeMux()
	mux.Handle("/metrics", handler)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("prometheus server error: %v", err)
		}
	}()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("prometheus shutdown error: %v", err)
		}
	}()
	return nil
}

func printSnapshot(snapshot model.Snapshot, displayFahrenheit bool, showDiagnostics bool, showOldFaults bool, showSettings bool) {
	fmt.Printf("[%s] Poll success\n", time.Now().Format(time.RFC3339))
	indoorTemp, indoorUnit := formatTemp(snapshot.IndoorTempC, 1, displayFahrenheit)
	outdoorTemp, outdoorUnit := formatTemp(snapshot.OutdoorTempC, 1, displayFahrenheit)
	outdoorUnitTemp, outdoorUnitLabel := formatTemp(snapshot.OutdoorUnitTempC, 1, displayFahrenheit)
	heatSetpoint, heatUnit := formatTemp(snapshot.HeatSetpointC, 1, displayFahrenheit)
	coolSetpoint, coolUnit := formatTemp(snapshot.CoolSetpointC, 1, displayFahrenheit)

	fmt.Printf("  Indoor:   %s %s, %s %%\n", indoorTemp, indoorUnit, fmtFloat(snapshot.IndoorHumPct, 0))
	fmt.Printf("  Outdoor:  %s %s, %s %% (unit %s %s)\n", outdoorTemp, outdoorUnit, fmtFloat(snapshot.OutdoorHumPct, 0), outdoorUnitTemp, outdoorUnitLabel)
	fmt.Printf("  Setpoint: heat %s %s, cool %s %s\n", heatSetpoint, heatUnit, coolSetpoint, coolUnit)
	fmt.Println("  Status:")
	fmt.Printf("    equipment_status:   %s\n", snapshot.EquipmentStatus)
	fmt.Printf("    operating_mode:     %s\n", snapshot.Mode)
	fmt.Printf("    outdoor_mode:       %s\n", orNA(snapshot.OutdoorMode))
	fmt.Printf("    ifc_operating_mode: %s\n", orNA(snapshot.IFCOperatingHeatCoolMode))
	fmt.Printf("  Current faults: known=%t, count=%d\n", snapshot.FaultStatusKnown, len(snapshot.CurrentFaults))
	fmt.Println("  Power:")
	fmt.Printf("    outdoor_power:      %s W\n", fmtFloat(snapshot.OutdoorPowerW, 0))
	fmt.Printf("    indoor_power_raw:   %s (raw units)\n", fmtFloat(snapshot.IndoorPowerRaw, 0))
	fmt.Printf("  Fans:     compressor %s rps, outdoor %s rpm, requested %s %%, actual %s %%\n",
		fmtFloat(snapshot.CompressorRPS, 1), fmtFloat(snapshot.OutdoorFanRPM, 0),
		fmtFloat(snapshot.FanRequestedPct, 0), fmtFloat(snapshot.IFCFanActualPct, 0))
	fmt.Printf("  Heat Demand:\n")
	fmt.Printf("    requested:          %s %%\n", fmtFloat(snapshot.IFCHeatRequestedPct, 0))
	fmt.Printf("    actual:             %s %%\n", fmtFloat(snapshot.IFCHeatActualPct, 0))
	fmt.Printf("  Cool Demand:\n")
	fmt.Printf("    requested:          %s %%\n", fmtFloat(snapshot.IFCCoolRequestedPct, 0))
	fmt.Printf("    actual:             %s %%\n", fmtFloat(snapshot.IFCCoolActualPct, 0))
	fmt.Println("  Airflow:")
	fmt.Printf("    air_handler_cfm:    %s\n", fmtFloat(snapshot.AHIndoorAirflowCFM, 0))
	fmt.Printf("    blower_cfm:         %s\n", fmtFloat(snapshot.IFCIndoorBlowerAirflowCFM, 0))
	if showSettings {
		fmt.Println("  Schedule:")
		fmt.Printf("    enabled:             %t\n", snapshot.ScheduleEnabled)
		fmt.Printf("    override:            %s\n", fmtOptionalInt(snapshot.ScheduleOverride))
		fmt.Printf("    override_duration:   %s mins\n", fmtOptionalInt(snapshot.ScheduleOverrideDurationMins))
		fmt.Printf("    heat_setpoint:       %s %s\n", formatTempValue(snapshot.HeatSetpointScheduleC, 1, displayFahrenheit), tempUnit(displayFahrenheit))
		fmt.Printf("    cool_setpoint:       %s %s\n", formatTempValue(snapshot.CoolSetpointScheduleC, 1, displayFahrenheit), tempUnit(displayFahrenheit))

		fmt.Println("  Away:")
		fmt.Printf("    geofencing_enabled:  %t\n", snapshot.GeofencingEnabled)
		fmt.Printf("    geofencing_active:   %t\n", snapshot.GeofencingAway)
		fmt.Printf("    heat_setpoint:       %s %s\n", formatTempValue(snapshot.HeatSetpointAwayC, 1, displayFahrenheit), tempUnit(displayFahrenheit))
		fmt.Printf("    cool_setpoint:       %s %s\n", formatTempValue(snapshot.CoolSetpointAwayC, 1, displayFahrenheit), tempUnit(displayFahrenheit))

		fmt.Println("  Night Mode:")
		fmt.Printf("    enabled:             %t\n", snapshot.NightModeEnabled)
		fmt.Printf("    active:              %t\n", snapshot.NightModeActive)
		fmt.Printf("    start_time:          %s mins\n", fmtOptionalInt(snapshot.NightModeStartMins))
		fmt.Printf("    stop_time:           %s mins\n", fmtOptionalInt(snapshot.NightModeStopMins))
	}

	fmt.Println("  Fan Circulate:")
	fmt.Printf("    mode:                %s\n", fmtOptionalInt(snapshot.FanCirculateMode))
	fmt.Printf("    active:              %t\n", snapshot.FanCirculateActive)
	fmt.Printf("    duration:            %s\n", fmtOptionalInt(snapshot.FanCirculateDuration))
	fmt.Printf("    start_time:          %s mins\n", fmtOptionalInt(snapshot.FanCirculateStartMins))
	fmt.Printf("    stop_time:           %s mins\n", fmtOptionalInt(snapshot.FanCirculateStopMins))
	fmt.Printf("    speed:               %s\n", fmtOptionalInt(snapshot.FanCirculateSpeed))

	fmt.Println("  Air Quality:")
	fmt.Printf("    indoor_aqi:          %s\n", fmtAQAvailable(snapshot.AQIndoorAvailable, snapshot.AQIndoorValue))
	fmt.Printf("    outdoor_aqi:         %s\n", fmtAQAvailable(snapshot.AQOutdoorAvailable, snapshot.AQOutdoorValue))
	fmt.Printf("    outdoor_ozone:       %s ppb\n", fmtFloat(snapshot.AQOutdoorOzonePPB, 0))
	fmt.Printf("    outdoor_particles:   %s ug/m3\n", fmtFloat(snapshot.AQOutdoorParticlesUGM3, 0))

	fmt.Println("  Weather:")
	fmt.Printf("    today_temp:          %s %s\n", formatTempValue(snapshot.WeatherTodayTempC, 1, displayFahrenheit), tempUnit(displayFahrenheit))
	fmt.Printf("    today_humidity:      %s %%\n", fmtFloat(snapshot.WeatherTodayHumPct, 0))

	recentFaults, olderFaults := splitFaultsByAge(snapshot.Faults, 30*24*time.Hour)
	if len(recentFaults) == 0 {
		fmt.Printf("  Faults:   none in last 30 days (%d older)\n", len(olderFaults))
	} else {
		fmt.Printf("  Faults:   %d in last 30 days (%d older)\n", len(recentFaults), len(olderFaults))
		for _, fault := range recentFaults {
			fmt.Printf("    - code=%d level=%d equipment=%d zone=%d sensor=%d occurred_at=%s\n",
				fault.Code, fault.Level, fault.Equipment, fault.ZoneNum, fault.SensorNum, formatFaultTime(fault.OccurredAt))
		}
	}

	if showOldFaults && len(olderFaults) > 0 {
		fmt.Println("  Older Faults:")
		for _, fault := range olderFaults {
			fmt.Printf("    - code=%d level=%d equipment=%d zone=%d sensor=%d occurred_at=%s\n",
				fault.Code, fault.Level, fault.Equipment, fault.ZoneNum, fault.SensorNum, formatFaultTime(fault.OccurredAt))
		}
	}

	if showDiagnostics {
		fmt.Println("  Diagnostics:")
		fmt.Printf("    compressor_current_raw:        %s\n", fmtFloat(snapshot.CompressorCurrentRaw, 0))
		fmt.Printf("    od_compressor_dc_voltage_raw:  %s\n", fmtFloat(snapshot.ODCompressorDCVoltageRaw, 0))
		fmt.Printf("    outdoor_fan2_current_raw:      %s\n", fmtFloat(snapshot.OutdoorFan2CurrentRaw, 0))
		fmt.Printf("    od_fan_motor_current_raw:      %s\n", fmtFloat(snapshot.ODFanMotorCurrentRaw, 0))
		fmt.Printf("    outdoor_suction_temp_raw:      %s\n", fmtFloat(snapshot.OutdoorSuctionTempRaw, 0))
		fmt.Printf("    eev_coil_suction_temp_raw:     %s\n", fmtFloat(snapshot.EEVCoilSuctionTempRaw, 0))
		fmt.Printf("    eev_coil_liquid_temp_raw:      %s\n", fmtFloat(snapshot.EEVCoilLiquidTempRaw, 0))
		fmt.Printf("    ah_suction_temp_raw:           %s\n", fmtFloat(snapshot.AHSuctionTempRaw, 0))
		fmt.Printf("    ah_liquid_temp_raw:            %s\n", fmtFloat(snapshot.AHLiquidTempRaw, 0))
		fmt.Printf("    ah_superheat_raw:              %s\n", fmtFloat(snapshot.AHSuperHeatRaw, 0))
		fmt.Printf("    indoor_superheat_avg_raw:      %s\n", fmtFloat(snapshot.IndoorSuperHeatMovingAvgRaw, 0))
		fmt.Printf("    eev_coil_subcool_raw:          %s\n", fmtFloat(snapshot.EEVCoilSubCoolRaw, 0))
		fmt.Printf("    od_subcool_corrected_raw:      %s\n", fmtFloat(snapshot.ODSubCoolTempCorrectedRaw, 0))
		fmt.Printf("    outdoor_high_pressure_raw:     %s\n", fmtFloat(snapshot.OutdoorHighPressureRaw, 0))
		fmt.Printf("    eev_coil_pressure_raw:         %s\n", fmtFloat(snapshot.EEVCoilPressureRaw, 0))
		fmt.Printf("    defrost_sensor_temp_raw:       %s\n", fmtFloat(snapshot.OutdoorDefrostSensorTempRaw, 0))
		fmt.Printf("    defrost_interval_raw:          %s\n", fmtFloat(snapshot.OutdoorDefrostIntervalRaw, 0))
		fmt.Printf("    force_defrost_active:          %t\n", snapshot.OutdoorForceDefrost)
		fmt.Printf("    defrost_heat_raw:              %s\n", fmtFloat(snapshot.OutdoorDefrostHeatRaw, 0))
		fmt.Printf("    outdoor_heat_max_rps:           %s\n", fmtFloat(snapshot.OutdoorHeatMaxRPS, 0))
		fmt.Printf("    outdoor_cool_max_rps:           %s\n", fmtFloat(snapshot.OutdoorCoolMaxRPS, 0))
		fmt.Printf("    outdoor_heat_max_rps_offset:    %s\n", fmtFloat(snapshot.OutdoorHeatMaxRPSOffset, 0))
		fmt.Printf("    outdoor_cool_max_rps_offset:    %s\n", fmtFloat(snapshot.OutdoorCoolMaxRPSOffset, 0))
		fmt.Printf("    gas_heat_on_delay_raw:         %s\n", fmtFloat(snapshot.GasHeatOnDelayRaw, 0))
		fmt.Printf("    gas_heat_off_delay_raw:        %s\n", fmtFloat(snapshot.GasHeatOffDelayRaw, 0))
		fmt.Printf("    heating_rated_power_raw:       %s\n", fmtFloat(snapshot.HeatingRatedPowerRaw, 0))
		fmt.Printf("    cooling_rated_power_raw:       %s\n", fmtFloat(snapshot.CoolingRatedPowerRaw, 0))
		fmt.Printf("    rated_power_upper_limit_raw:   %s\n", fmtFloat(snapshot.RatedPowerUpperLimitRaw, 0))
	}
}

func fmtFloat(value float64, decimals int) string {
	if math.IsNaN(value) {
		return "n/a"
	}
	format := "%." + fmt.Sprintf("%d", decimals) + "f"
	return fmt.Sprintf(format, value)
}

func formatTemp(value float64, decimals int, displayFahrenheit bool) (string, string) {
	if math.IsNaN(value) {
		if displayFahrenheit {
			return "n/a", "F"
		}
		return "n/a", "C"
	}
	if displayFahrenheit {
		value = value*9/5 + 32
		return fmtFloat(value, decimals), "F"
	}
	return fmtFloat(value, decimals), "C"
}

func formatTempValue(value float64, decimals int, displayFahrenheit bool) string {
	if math.IsNaN(value) {
		return "n/a"
	}
	if displayFahrenheit {
		value = value*9/5 + 32
	}
	return fmtFloat(value, decimals)
}

func tempUnit(displayFahrenheit bool) string {
	if displayFahrenheit {
		return "F"
	}
	return "C"
}

func fmtOptionalInt(value int) string {
	if value < 0 {
		return "n/a"
	}
	return fmt.Sprintf("%d", value)
}

func fmtAQAvailable(available bool, value float64) string {
	if !available {
		return "n/a"
	}
	return fmtFloat(value, 0)
}

func splitFaultsByAge(faults []model.Fault, maxAge time.Duration) ([]model.Fault, []model.Fault) {
	if len(faults) == 0 {
		return nil, nil
	}
	cutoff := time.Now().Add(-maxAge)
	recent := make([]model.Fault, 0, len(faults))
	older := make([]model.Fault, 0, len(faults))

	for _, fault := range faults {
		if fault.OccurredAt.IsZero() || fault.OccurredAt.Before(cutoff) {
			older = append(older, fault)
			continue
		}
		recent = append(recent, fault)
	}
	return recent, older
}

func formatFaultTime(value time.Time) string {
	if value.IsZero() {
		return "n/a"
	}
	return value.Format(time.RFC3339)
}

func orNA(value string) string {
	if value == "" {
		return "n/a"
	}
	return value
}

// Retry only within the current poll budget. Longer Retry-After values defer the next poll.

func retryBackoff(attempt int, err error) time.Duration {
	var api *poller.HTTPError
	if errors.As(err, &api) && api.RetryAfter > 0 {
		return api.RetryAfter
	}
	return time.Duration(1<<uint(attempt))*time.Second + time.Duration(rand.IntN(1000))*time.Millisecond
}
