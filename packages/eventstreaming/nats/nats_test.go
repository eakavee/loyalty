package nats_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/oolio-group/pkg/eventstreaming"
	"github.com/oolio-group/pkg/eventstreaming/events"
	"github.com/oolio-group/pkg/eventstreaming/nats"
	"github.com/oolio-group/pkg/eventstreaming/options"

	"github.com/nats-io/nats-server/v2/server"
	jetstream "github.com/nats-io/nats.go"
)

type testFixture struct {
	eb eventstreaming.EventBroker
	js jetstream.JetStreamContext
}

func newTestFixture(t *testing.T, stream string, opt ...options.OptionFn) (*testFixture, func()) {
	t.Helper()

	s := startServer(t, server.RANDOM_PORT)
	address := "nats://" + s.Addr().String()

	eb := nats.NewBroker(logger, []string{address}, opt...)
	if err := eb.Init(stream); err != nil {
		t.Fatalf("expected connection to succeed, got %s", err.Error())
	}

	js, err := eb.GetJetStream()
	if err != nil {
		t.Fatalf("could not get JetStreamContext")
	}

	helper := &testFixture{
		js: js,
		eb: eb,
	}
	_, err = helper.js.AddStream(&jetstream.StreamConfig{
		Name:     stream,
		Subjects: []string{stream + ".*"},
		NoAck:    false,
	})
	if err != nil {
		t.Fatalf("could not create stream for %s.* topic. %s", stream, err.Error())
	}

	return helper, s.Shutdown
}

func startServer(t *testing.T, port int) (s *server.Server) {
	t.Helper()
	s = server.New(&server.Options{
		Host:           "127.0.0.1",
		Port:           port,
		NoLog:          true,
		NoSigs:         true,
		MaxControlLine: 2048,
		JetStream:      true,
	})

	go server.Run(s)

	if !s.ReadyForConnections(2 * time.Second) {
		t.Fatal("starting nats server: timeout")
	}
	return s
}

var logger = slog.Default()

func TestInit(t *testing.T) {
	// Test error returned when it cannot make a connection
	broker := nats.NewBroker(logger, []string{"nats://invalid"})
	if err := broker.Init("test"); err == nil {
		t.Fatalf("expected connection error, got nil")
	}

	// Test connection to default nats server address
	// https://github.com/nats-io/nats.go/blob/a1017eec10b0/nats.go#L52
	s := startServer(t, server.DEFAULT_PORT)
	defer s.Shutdown()

	broker = nats.NewBroker(logger, []string{})
	if err := broker.Init("test"); err == nil {
		t.Fatalf("expected connection to fail")
	}

	// Test connection to given server address
	s = startServer(t, server.RANDOM_PORT)
	defer s.Shutdown()

	broker = nats.NewBroker(logger, []string{"nats://" + s.Addr().String()})
	if err := broker.Init("test"); err != nil {
		t.Fatalf("expected connection to succeed, got %s", err.Error())
	}
}

func TestSubscribe(t *testing.T) {
	helper, cleanup := newTestFixture(t, "test-subscribe")
	defer cleanup()

	done := make(chan events.EventEnvelope)
	err := helper.eb.Subscribe("test-subscribe.>", "group", func(ctx context.Context, e events.EventEnvelope) error {
		done <- e
		return nil
	})
	if err != nil {
		t.Fatalf("expected subscribe to succeed, got %s", err.Error())
	}

	// Valid event, should be received by subscriber
	data, _ := json.Marshal(events.EventEnvelope{
		EventId:   "1",
		EventType: 1,
		EventData: "data",
		Metadata:  events.EventMetadata{},
		Timestamp: 0,
	})
	helper.js.Publish("test-subscribe.topic", data)
	// Should produce an unmarshall error, this event will not be received
	helper.js.Publish("test-subscribe.topic", []byte("{invalidjson"))

	event := <-done
	if got, wanted := event.EventData, "data"; got != wanted {
		t.Fatalf("expected event data to be %s, got %s", wanted, got)
	}
	if got, wanted := event.EventId, "1"; got != wanted {
		t.Fatalf("expected event data to be %s, got %s", wanted, got)
	}
}

func TestMultipleSubscriptions(t *testing.T) {
	helper, cleanup := newTestFixture(t, "test-multi")
	defer cleanup()

	var wg sync.WaitGroup
	// create multiple subscriptions on the same topic, but with different queue group names
	// expect message to be delivered to all subscriptions
	for _, group := range []string{"one", "two", "three"} {
		wg.Add(1)
		err := helper.eb.Subscribe("test-multi.>", group, func(ctx context.Context, e events.EventEnvelope) error {
			defer wg.Done()
			t.Log(group)
			return nil
		})
		if err != nil {
			t.Fatalf("expected subscribe to succeed, got %s", err.Error())
		}
	}

	// Valid event, should be received by subscriber
	data, _ := json.Marshal(events.EventEnvelope{
		EventId:   "1",
		EventType: 1,
		EventData: "data",
		Metadata:  events.EventMetadata{},
		Timestamp: 0,
	})
	helper.js.Publish("test-multi.topic", data)

	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	go func() {
		wg.Wait()
		stop()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
			t.Fatalf("expected all subscriptions to be invoked and wait group to finish")
		}
	}
}

func TestMessageContext(t *testing.T) {
	helper, cleanup := newTestFixture(t, "test-ctx")
	defer cleanup()

	done := make(chan context.Context)
	err := helper.eb.Subscribe("test-ctx.>", "ctx", func(ctx context.Context, _ events.EventEnvelope) error {
		done <- ctx
		return nil
	})
	if err != nil {
		t.Fatalf("expected subscribe to succeed, got %s", err.Error())
	}

	// Valid event, should be received by subscriber
	data, _ := json.Marshal(events.EventEnvelope{
		EventId:   "1",
		EventType: 1,
		EventData: "data",
		Metadata: events.EventMetadata{
			AggregateType: "Test",
			AggregateId:   "uuid",
		},
	})
	helper.js.Publish("test-ctx.topic", data)

	ctx := <-done
	if ctx == nil {
		t.Fatalf("expected context to be non nil")
	}

	meta, ok := ctx.Value(events.ContextKeyEventMeta).(*events.ContextValueEventMeta)
	if !ok || meta == nil {
		t.Fatalf("expected context value to be present; got nil")
	}
	if got, wanted := meta.EventID, "1"; got != wanted {
		t.Fatalf("expected event id to be %s, got %s", wanted, got)
	}
}

func TestPublishMessage(t *testing.T) {
	helper, cleanup := newTestFixture(t, "test-pub")
	defer cleanup()

	err := helper.eb.Publish(context.TODO(), events.Message{
		AggregateType: "test-pub",
		Data:          []byte("data"),
		AggregateId:   "1",
		EventType:     2,
	})
	if err != nil {
		t.Fatalf("expected publish to succeed, got %s", err.Error())
	}

	sub, _ := helper.js.SubscribeSync("test-pub.>")
	msg, _ := sub.NextMsg(5 * time.Second)
	var event events.EventEnvelope
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		t.Errorf("expected to recieve publised event")
	}
	if got, wanted := event.EventData, "data"; got != wanted {
		t.Fatalf("expected event data to be %s, got %s", wanted, got)
	}
}

func TestSubscriberPanic(t *testing.T) {
	helper, cleanup := newTestFixture(t, "test-panic", options.WithHandlerRetries(1, 0))
	defer cleanup()

	done := make(chan bool)
	err := helper.eb.Subscribe("test-panic.>", "panic", func(ctx context.Context, e events.EventEnvelope) error {
		done <- true
		panic("can we recover?")
	})
	if err != nil {
		t.Fatalf("expected subscribe to succeed, got %s", err.Error())
	}

	// Valid event, should be received by subscriber
	data, _ := json.Marshal(events.EventEnvelope{
		EventId:   "1",
		EventType: 1,
		EventData: "data",
		Metadata:  events.EventMetadata{},
		Timestamp: 0,
	})
	helper.js.Publish("test-panic.topic", data)

	<-done
	t.Log("this line wouldn't print itself if we did not recover!")
}

func TestGracefulShutdown(t *testing.T) {
	helper, cleanup := newTestFixture(t, "test-shutdown")
	defer cleanup()

	eventReceivedCh := make(chan bool)
	var event events.EventEnvelope
	err := helper.eb.Subscribe("test-shutdown.>", "group", func(ctx context.Context, e events.EventEnvelope) error {
		t.Log("Subscriber got message")
		// Context of event received gets set.
		close(eventReceivedCh)
		time.Sleep(100 * time.Millisecond)
		event = e
		t.Log("Subscriber processed event")
		return nil
	})
	if err != nil {
		t.Fatalf("expected subscribe to succeed, got %s", err.Error())
	}

	// Valid event, should be received by subscriber
	data, _ := json.Marshal(events.EventEnvelope{
		EventId:   "1",
		EventType: 1,
		EventData: "data",
		Metadata:  events.EventMetadata{},
		Timestamp: 0,
	})
	helper.js.Publish("test-shutdown.topic", data)

	// Waiting for event to be received
	<-eventReceivedCh

	ctx, done := context.WithCancel(context.Background())
	go func() {
		helper.eb.Shutdown()
		done()
	}()

	t.Log("shutting down called")
	<-ctx.Done()
	t.Log("shut down complete")

	if got, wanted := event.EventId, "1"; got != wanted {
		t.Fatalf("expected event data to be %s, got %s", wanted, got)
	}
}
