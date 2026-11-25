package model

import (
	"encoding/json"
	"time"
)

// RawSnapshot carries the raw JSON plus a parsed map for normalization.
type RawSnapshot struct {
	Timestamp time.Time
	Payload   json.RawMessage
	Parsed    map[string]any
}
