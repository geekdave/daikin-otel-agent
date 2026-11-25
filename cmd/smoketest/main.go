package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/normalizer"
	"github.com/geekdave/daikin-otel-agent/internal/poller"
)

func main() {
	inputPath := flag.String("input", "sample.json", "path to a Daikin deviceData JSON payload")
	flag.Parse()

	payload, err := os.ReadFile(*inputPath)
	if err != nil {
		exitWithError(fmt.Errorf("read input: %w", err))
	}

	raw, err := poller.DecodeRawSnapshot(payload)
	if err != nil {
		exitWithError(fmt.Errorf("decode payload: %w", err))
	}

	snapshot, err := normalizer.Normalize(raw)
	if err != nil {
		exitWithError(fmt.Errorf("normalize payload: %w", err))
	}

	printSnapshot(snapshot)
}

func printSnapshot(snapshot model.Snapshot) {
	fmt.Println("Daikin OTel Smoke Test")
	fmt.Println("----------------------")

	displayFahrenheit, err := parseDisplayUnits(os.Getenv("DAIKIN_DISPLAY_UNITS"))
	if err != nil {
		exitWithError(err)
	}

	indoorTemp, indoorUnit := formatTemp(snapshot.IndoorTempC, 1, displayFahrenheit)
	outdoorTemp, outdoorUnit := formatTemp(snapshot.OutdoorTempC, 1, displayFahrenheit)
	outdoorUnitTemp, outdoorUnitLabel := formatTemp(snapshot.OutdoorUnitTempC, 1, displayFahrenheit)
	heatSetpoint, heatUnit := formatTemp(snapshot.HeatSetpointC, 1, displayFahrenheit)
	coolSetpoint, coolUnit := formatTemp(snapshot.CoolSetpointC, 1, displayFahrenheit)

	fmt.Printf("Timestamp:            %s\n", snapshot.Timestamp.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("Indoor Temp:          %s %s\n", indoorTemp, indoorUnit)
	fmt.Printf("Indoor Humidity:      %s %%\n", fmtFloat(snapshot.IndoorHumPct, 0))
	fmt.Printf("Outdoor Temp:         %s %s\n", outdoorTemp, outdoorUnit)
	fmt.Printf("Outdoor Unit Temp:    %s %s\n", outdoorUnitTemp, outdoorUnitLabel)
	fmt.Printf("Outdoor Humidity:     %s %%\n", fmtFloat(snapshot.OutdoorHumPct, 0))
	fmt.Printf("Heat Setpoint:        %s %s\n", heatSetpoint, heatUnit)
	fmt.Printf("Cool Setpoint:        %s %s\n", coolSetpoint, coolUnit)
	fmt.Printf("Equipment Status:     %s\n", snapshot.EquipmentStatus)
	fmt.Printf("Mode:                 %s\n", snapshot.Mode)
	fmt.Printf("Outdoor Mode:         %s\n", orNA(snapshot.OutdoorMode))
	fmt.Printf("Compressor Speed:     %s rps\n", fmtFloat(snapshot.CompressorRPS, 1))
	fmt.Printf("Outdoor Fan Speed:    %s rpm\n", fmtFloat(snapshot.OutdoorFanRPM, 0))
	fmt.Printf("Fan Requested:        %s %%\n", fmtFloat(snapshot.FanRequestedPct, 0))
	fmt.Printf("Fan Actual:           %s %%\n", fmtFloat(snapshot.FanActualPct, 0))
	fmt.Printf("Outdoor Power:        %s W\n", fmtFloat(snapshot.OutdoorPowerW, 0))
	fmt.Printf("Indoor Power (raw):   %s\n", fmtFloat(snapshot.IndoorPowerRaw, 0))

	fmt.Printf("Current Faults:       known=%t count=%d\n", snapshot.FaultStatusKnown, len(snapshot.CurrentFaults))
	if len(snapshot.Faults) == 0 {
		fmt.Println("Fault History:        none")
		return
	}

	fmt.Printf("Fault History:        %d stored events\n", len(snapshot.Faults))
	for _, fault := range snapshot.Faults {
		fmt.Printf("- code=%d level=%d equipment=%d zone=%d sensor=%d occurred_at=%s\n",
			fault.Code, fault.Level, fault.Equipment, fault.ZoneNum, fault.SensorNum, formatFaultTime(fault.OccurredAt))
	}
}

func exitWithError(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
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

func parseDisplayUnits(raw string) (bool, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" || raw == "c" || raw == "celsius" {
		return false, nil
	}
	if raw == "f" || raw == "fahrenheit" {
		return true, nil
	}
	return false, fmt.Errorf("DAIKIN_DISPLAY_UNITS must be 'c', 'celsius', 'f', or 'fahrenheit'")
}

func orNA(value string) string {
	if value == "" {
		return "n/a"
	}
	return value
}

func formatFaultTime(value time.Time) string {
	if value.IsZero() {
		return "n/a"
	}
	return value.Format(time.RFC3339)
}
