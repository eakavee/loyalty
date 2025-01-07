package nats

import (
	"context"
	"log/slog"

	"github.com/oolio-group/pkg/eventstreaming/events"

	"github.com/nats-io/nats.go"
)

// TODO: protobuf marhslling for performance
// TODO: store event proto schema in JS object store
func (self *broker) Publish(ctx context.Context, message events.Message) error {
	event := message.ToEvent()
	subject := event.Subject()
	data, err := event.Marshal()
	if err != nil {
		self.logger.Error("error marshalling event", slog.Any("error", err))
		return err
	}

	// https://docs.nats.io/using-nats/developer/develop_jetstream/model_deep_dive#message-deduplication
	ack, err := self.js.Publish(subject, data, nats.MsgId(event.EventId))
	if err != nil {
		return err
	}
	if ack.Duplicate {
		self.logger.Warn("duplicate event published", slog.String("eventId", event.EventId))
	}
	self.logger.Debug("message published", slog.Uint64("sequence", ack.Sequence), slog.String("stream", ack.Stream))
	return nil
}
