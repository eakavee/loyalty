package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
)

type Message struct {
	AggregateId   string
	AggregateType string
	EventType     EventType
	Data          []byte
}

type EventMetadata struct {
	AggregateType string
	AggregateId   string
}

type EventEnvelope struct {
	EventId   string
	EventType EventType
	EventData string
	Metadata  EventMetadata
	Timestamp int64
}

type MsgHandler = func(ctx context.Context, event EventEnvelope) error

func (e *EventEnvelope) Subject() string {
	return fmt.Sprintf("%s.%d", e.Metadata.AggregateType, e.EventType)
}

// Serialize event data to publishable format
// Marshalls data into JSON now, could be protobuf later.
// This function provides convenient abstraction for the marshalling logic
func (e *EventEnvelope) Marshal() ([]byte, error) {
	bytes, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}

	return bytes, nil
}

// Convert a Message into Event
// Each event is equipped with a new uuid and timestamp
func (m *Message) ToEvent() *EventEnvelope {
	id := ulid.Make()
	now := time.Now()
	event := &EventEnvelope{
		EventId:   id.String(),
		EventType: m.EventType,
		EventData: string(m.Data),
		Metadata:  EventMetadata{AggregateId: m.AggregateId, AggregateType: m.AggregateType},
		Timestamp: now.UnixMicro(),
	}
	return event
}

func Unmarshall(data []byte, out interface{}) error {
	return json.Unmarshal(data, out)
}
