package eventstreaming_test

import (
	"context"
	"log"

	"github.com/oolio-group/pkg/eventstreaming"
	"github.com/oolio-group/pkg/eventstreaming/events"
)

type ExampleBroker struct{}

func (eb *ExampleBroker) Init(clientID string) error {
	// Initialize connection to event streaming server
	log.Println("connected with clientID", clientID)
	return nil
}

func (eb *ExampleBroker) Publish(ctx context.Context, message events.Message) error {
	log.Println("published message", message)
	return nil
}

func (eb *ExampleBroker) Subscribe(sub string, group string, handler events.MsgHandler) error {
	// Create a subscription for the given subject
	// Call given handler function whenever a message is received from streamer
	log.Println("subscription created")
	return nil
}

func (eb *ExampleBroker) Shutdown() {
	// Close connection with streaming servers
	// Perform teardown logic, clear memory etc
	log.Println("closing connection")
}

// A function that accepts any valid implementation of EventBroker
func GenericAction(eb eventstreaming.EventBroker) {
	eb.Publish(context.TODO(), events.Message{
		Data: []byte("sample-data"),
	})
}

func ExampleEventBroker() {
	eb := &ExampleBroker{}
	eb.Init("producer")

	eb.Publish(context.TODO(), events.Message{
		AggregateId:   "tid-1",
		AggregateType: "Transactions",
		EventType:     events.EventType(1),
		Data:          []byte("data"),
	})

	// Use the interface to call generic methods
	GenericAction(eb)
}
