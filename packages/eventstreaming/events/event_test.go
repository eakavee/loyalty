package events_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/oolio-group/pkg/eventstreaming/events"

	"github.com/oklog/ulid/v2"
)

var txnRequested events.EventType = 1
var adyenTerminalForward events.EventType = 2

func TestMessageToEvent(t *testing.T) {
	msg := events.Message{
		AggregateType: "Txns",
		EventType:     txnRequested,
		AggregateId:   "txn-1",
		Data:          []byte("this is a txn"),
	}
	event := msg.ToEvent()

	// event should have a unique id of length 32
	if _, err := ulid.Parse(event.EventId); err != nil {
		t.Errorf("expected EventId to be a valid uuid, got %v", event.EventId)
	}

	// event should have timestamp with milli second accuracy
	got := len(fmt.Sprintf("%d", event.Timestamp))

	if want := len(fmt.Sprintf("%d", time.Now().UnixMicro())); got != want {
		t.Errorf("expected timestamp to have milli seconds accuracy, got %d", event.Timestamp)
	}

	// test event type
	if event.EventType != txnRequested {
		t.Errorf("expected EventType to be %v, got %v", txnRequested, event.EventType)
	}

	// event should have metadata from message
	if event.Metadata.AggregateType != msg.AggregateType || event.Metadata.AggregateId != msg.AggregateId {
		t.Errorf("expected metadata to be composed of message attributes")
	}
}

// test: subject should be of AggregateType.EventType format
func TestSubject(t *testing.T) {
	e := events.EventEnvelope{
		EventId:   "123",
		EventType: txnRequested,
		EventData: "sample",
		Metadata: events.EventMetadata{
			AggregateType: "Transactions",
			AggregateId:   "abc",
		},
		Timestamp: time.Now().UnixMicro(),
	}
	sub := e.Subject()
	expected := fmt.Sprintf("%v.%v", "Transactions", txnRequested)
	if sub != expected {
		t.Errorf("subject should be %s but got %s", expected, sub)
	}

	e = events.EventEnvelope{
		EventType: adyenTerminalForward,
		Metadata: events.EventMetadata{
			AggregateType: "Adyen",
		},
	}
	sub = e.Subject()
	expected = fmt.Sprintf("%v.%v", "Adyen", adyenTerminalForward)
	if sub != expected {
		t.Errorf("subject should be %s but got %s", expected, sub)
	}
}

// tests for Event.Marshall
func TestEventMarshal(t *testing.T) {
	msg := events.Message{
		AggregateType: "Txns",
		EventType:     txnRequested,
		AggregateId:   "txn-1",
		Data:          []byte("this is a txn"),
	}
	event := msg.ToEvent()
	data, err := event.Marshal()
	if err != nil {
		t.Errorf("expected marshall to succeed without error, got %v", err)
	}
	if data == nil {
		t.Errorf("expected data to be a string, got nil")
	}
}
