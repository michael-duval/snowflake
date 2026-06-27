package snowflake

import (
	"testing"
)

// timestampOf extracts the raw timestamp bits Encode packed into the ID.
// (ID.Time adds epoch back, so it can't be used to recover the raw input.)
func timestampOf(id ID) uint64 {
	return uint64(id) >> timestampShift
}

func TestEncodeRoundTrip(t *testing.T) {
	tests := []struct {
		id        string
		name      string
		timestamp uint64
		workerID  uint16
		sequence  uint16
	}{
		{"1.1.1", "valid typical tuple round-trip", 100000, 23, 100},
		{"1.1.2", "all zero fields", 0, 0, 0},
		{"1.1.3", "all max fields", (1 << 41) - 1, maxWorkerID, maxSequence},
	}

	for _, tt := range tests {
		t.Run(tt.id+" "+tt.name, func(t *testing.T) {
			id, err := Encode(tt.timestamp, tt.workerID, tt.sequence)
			if err != nil {
				t.Fatalf("Encode(%d, %d, %d) unexpected error: %v",
					tt.timestamp, tt.workerID, tt.sequence, err)
			}

			if got := timestampOf(id); got != tt.timestamp {
				t.Errorf("timestamp: got %d, want %d", got, tt.timestamp)
			}
			if got := id.WorkerID(); got != tt.workerID {
				t.Errorf("workerID: got %d, want %d", got, tt.workerID)
			}
			if got := id.Sequence(); got != tt.sequence {
				t.Errorf("sequence: got %d, want %d", got, tt.sequence)
			}
		})
	}
}

// 1.1.2: the all-zero tuple must encode to exactly ID(0).
func TestEncodeAllZeroIsZeroID(t *testing.T) {
	id, err := Encode(0, 0, 0)
	if err != nil {
		t.Fatalf("Encode(0, 0, 0) unexpected error: %v", err)
	}
	if id != 0 {
		t.Errorf("ID: got %d, want 0", id)
	}
}

// Fields must occupy disjoint bit ranges — a worker/sequence value must not
// bleed into the timestamp bits and vice versa.
func TestEncodeFieldIndependence(t *testing.T) {
	id, err := Encode(1, maxWorkerID, maxSequence)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := timestampOf(id); got != 1 {
		t.Errorf("timestamp: got %d, want 1", got)
	}
	if got := id.WorkerID(); got != maxWorkerID {
		t.Errorf("workerID: got %d, want %d", got, maxWorkerID)
	}
	if got := id.Sequence(); got != maxSequence {
		t.Errorf("sequence: got %d, want %d", got, maxSequence)
	}
}

func TestEncodeSequenceOverflow(t *testing.T) {
	if _, err := Encode(1, 0, maxSequence+1); err == nil {
		t.Errorf("Encode with sequence %d: expected error, got nil", maxSequence+1)
	}
}
