package model

import "time"

// Fault represents an active or recent fault from the thermostat payload.
type Fault struct {
	Code       int
	Level      int
	Equipment  int
	ZoneNum    int
	SensorNum  int
	OccurredAt time.Time
}
