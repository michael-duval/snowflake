package snowflake

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"
)

// Bit layout (63 usable bits of int64):
//   [63]      sign bit — always 0
//   [62..22]  41 bits — milliseconds since epoch
//   [21..12]  10 bits — worker ID (0–1023)
//   [11..0]   12 bits — sequence (0–4095)

const (
	workerBits     = 10
	sequenceBits   = 12
	maxWorkerID    = (1 << workerBits) - 1   // 1023
	maxSequence    = (1 << sequenceBits) - 1 // 4095
	maxTimeStamp   = (1 << 41) - 1           // 2199023255551
	workerShift    = sequenceBits
	timestampShift = workerBits + sequenceBits

	// Custom epoch: 2026-04-01 07:00:00 UTC in milliseconds
	epoch = 1775026800000
)

type ID int64

func (id ID) Time() time.Time {
	ms := int64(id)>>timestampShift + epoch
	return time.UnixMilli(ms).UTC()
}

func (id ID) WorkerID() uint16 {
	return uint16((int64(id) >> workerShift) & maxWorkerID)
}

func (id ID) Sequence() uint16 {
	return uint16(int64(id) & maxSequence)
}

func (id ID) String() string {
	return strconv.FormatInt(int64(id), 10)
}

func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.String())
}

func (id *ID) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*id = ID(v)
	return nil
}

type Generator struct {
	mu            sync.Mutex
	workerID      uint16
	sequence      uint16
	lastTimestamp uint64
}

func New(workerID uint16) (*Generator, error) {
	if workerID > maxWorkerID {
		return nil, fmt.Errorf("workerID %d exceeds maximum %d", workerID, maxWorkerID)
	}
	now := time.Now().UnixMilli()
	if now < epoch {
		return nil, fmt.Errorf("system clock %d is before epoch %d", now, epoch)
	}
	return &Generator{
		workerID:      workerID,
		sequence:      0,
		lastTimestamp: 0,
	}, nil
}

func Encode(timestamp uint64, workerID uint16, sequence uint16) (ID, error) {
	if sequence > maxSequence {
		return 0, fmt.Errorf("sequence %d exceeds maximum %d", sequence, maxSequence)
	}

	if timestamp > maxTimeStamp {
		return 0, fmt.Errorf("timestamp %d exceeds maximum %d", timestamp, maxTimeStamp)
	}

	return ID(
		(timestamp << timestampShift) |
			(uint64(workerID) << workerShift) |
			uint64(sequence),
	), nil
}

func (g *Generator) Next() (ID, error) {
	panic("not implemented")
}
