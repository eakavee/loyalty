package events_test

import (
	"context"
	"testing"
	"time"

	"github.com/oolio-group/pkg/eventstreaming/events"
)

func TestCreateContext(t *testing.T) {
	event := &events.EventEnvelope{
		EventId:   "test-id",
		EventType: 0,
		EventData: "value",
		Metadata: events.EventMetadata{
			AggregateType: "Orders",
			AggregateId:   "order-id",
		},
		Timestamp: time.Now().UnixMilli(),
	}
	ctx := events.CreateContext(context.Background(), event)
	val, ok := ctx.Value(events.ContextKeyEventMeta).(*events.ContextValueEventMeta)
	if !ok {
		t.Fatalf("expected context value to be retrieved, got not ok")
	}
	if val == nil {
		t.Fatalf("expected context value to be non nil")
	}
	if val.EventID != event.EventId {
		t.Errorf("expected id to be %s; got %s", event.EventId, val.EventID)
	}
	if val.EventType != event.EventType {
		t.Errorf("expected type to be %d; got %d", event.EventType, val.EventType)
	}
	if val.Metadata.AggregateType != event.Metadata.AggregateType {
		t.Errorf("expected aggregate to be %s; got %s", event.Metadata.AggregateType, val.Metadata.AggregateType)
	}
	if val.Metadata.AggregateType != event.Metadata.AggregateType {
		t.Errorf("expected aggregate to be %s; got %s", event.Metadata.AggregateId, val.Metadata.AggregateId)
	}
}
