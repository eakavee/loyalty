package mockbroker

import (
	"context"

	"github.com/oolio-group/pkg/eventstreaming/events"
)

type TestBroker struct {
	Subscription events.MsgHandler
}

// Publish implements eventstreaming.EventBroker.
func (eb *TestBroker) Publish(ctx context.Context, msg events.Message) error {
	event := msg.ToEvent()
	if eb.Subscription != nil {
		return eb.Subscription(context.TODO(), *event)
	}
	return nil
}

func (eb *TestBroker) Init(_ string) error {
	return nil
}

func (eb *TestBroker) Subscribe(sub string, group string, handler events.MsgHandler) error {
	eb.Subscription = handler
	return nil
}

func (nb *TestBroker) Shutdown() {}
