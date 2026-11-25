package main

import (
	"math"
	"testing"
)

func TestParseDisplayUnits(t *testing.T) {
	cases := []struct {
		input   string
		wantF   bool
		wantErr bool
	}{
		{"", false, false},
		{"c", false, false},
		{"celsius", false, false},
		{"f", true, false},
		{"fahrenheit", true, false},
		{"kelvin", false, true},
	}

	for _, tc := range cases {
		got, err := parseDisplayUnits(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for %q", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.input, err)
		}
		if got != tc.wantF {
			t.Fatalf("unexpected result for %q: %v", tc.input, got)
		}
	}
}

func TestFormatTemp(t *testing.T) {
	value, unit := formatTemp(0, 1, false)
	if value != "0.0" || unit != "C" {
		t.Fatalf("unexpected format temp: %s %s", value, unit)
	}
	value, unit = formatTemp(0, 1, true)
	if value != "32.0" || unit != "F" {
		t.Fatalf("unexpected format temp: %s %s", value, unit)
	}
	value, unit = formatTemp(math.NaN(), 1, true)
	if value != "n/a" || unit != "F" {
		t.Fatalf("unexpected format temp NaN: %s %s", value, unit)
	}
}
