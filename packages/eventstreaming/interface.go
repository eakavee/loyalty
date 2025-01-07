// Package eventstreaming implements abstraction for event brokers like NATS, Kafaka etc
//
// It is used to publish and subscribe to events.
//
// Usage:
//
//	eb := nats.NewBroker(log.NewFactory("nats"), []string{"nats://localhost:4222"})
//	err := eb.Init("service-group")
//	if err != nil {
//	  panic(err)
//	}
//	eb.Publish(events.Message{...})
//	eb.Subscribe("topic", func(...))
//	eb.Shutdown()
//
// Init must be called before executing operations such as publish or subscribe
// Shutdown can be used to gracefully terminate connections and drain subscriptions
package eventstreaming

import (
	"context"

	"github.com/oolio-group/pkg/eventstreaming/events"
)

type Publisher interface {
	Publish(ctx context.Context, event events.Message) error
}

type Subscriber interface {
	Subscribe(sub string, group string, handler events.MsgHandler) error
}

type EventBroker interface {
	Publisher
	Subscriber
	Init(clientID string) error
	Shutdown()
}

// TODO: Write functions to Publish and Subscribe to message, agnostic to Publisher/Subscriber impl
