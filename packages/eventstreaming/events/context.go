package events

import (
	"context"
	"log/slog"
)

type contextKey string

const (
	ContextKeyEventMeta contextKey = "eventMeta"
)

type ContextValueEventMeta struct {
	EventID   string        `json:"eventId"`
	EventType EventType     `json:"eventType"`
	Metadata  EventMetadata `json:"metadata"`
}

func (m ContextValueEventMeta) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", m.EventID),
		slog.Int("type", int(m.EventType)),
		slog.String("aggregate", m.Metadata.AggregateType),
		slog.String("aggregateId", m.Metadata.AggregateId),
	)
}

// Create a new context from the given event with event metadata values
func CreateContext(ctx context.Context, e *EventEnvelope) context.Context {
	meta := &ContextValueEventMeta{
		EventID:   e.EventId,
		EventType: e.EventType,
		Metadata:  e.Metadata,
	}
	return context.WithValue(ctx, ContextKeyEventMeta, meta)
}
