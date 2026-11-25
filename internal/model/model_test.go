package model

import "testing"

func TestFaultZeroValue(t *testing.T) {
	var fault Fault
	if !fault.OccurredAt.IsZero() {
		t.Fatalf("expected zero time")
	}
}

func TestSnapshotZeroValue(t *testing.T) {
	var snapshot Snapshot
	if snapshot.Raw != nil {
		t.Fatalf("expected nil raw")
	}
}
