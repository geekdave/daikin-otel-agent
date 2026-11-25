package poller

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/model"
)

// DecodeRawSnapshot parses a JSON payload into a RawSnapshot.
func DecodeRawSnapshot(payload []byte) (model.RawSnapshot, error) {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()

	parsed := make(map[string]any)
	if err := decoder.Decode(&parsed); err != nil {
		return model.RawSnapshot{}, err
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return model.RawSnapshot{}, errors.New("trailing data in deviceData response")
	}
	if err := model.ValidateDeviceData(parsed); err != nil {
		return model.RawSnapshot{}, err
	}
	return model.RawSnapshot{
		Timestamp: time.Now().UTC(),
		Payload:   payload,
		Parsed:    parsed,
	}, nil
}
