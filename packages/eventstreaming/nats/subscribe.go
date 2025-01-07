package nats

import (
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/oolio-group/pkg/eventstreaming/events"

	"github.com/nats-io/nats.go"
)

// Create a push based subscriber on the provider subject.
// Provided handler is called when a message is received
// FIXME: check if subscription.UnSubscribe needs to be called
func (self *broker) Subscribe(sub, group string, handler events.MsgHandler) error {
	var (
		log       = self.logger
		opt       = self.options
		queueName = fmt.Sprintf("%s_%s", self.clientID, group)
	)

	callback := func(msg *nats.Msg) {
		msg.InProgress()
		meta, _ := msg.Metadata()
		log := log.With(slog.String("subject", msg.Subject), slog.Any("sequence", meta.Sequence))

		defer func() {
			if r := recover(); r != nil {
				log.Warn("recovered in handler", slog.Any("msg", r))
				msg.NakWithDelay(time.Duration(meta.NumDelivered) * self.options.RetryDelay)
				debug.PrintStack()
			}
		}()

		var event events.EventEnvelope
		err := events.Unmarshall(msg.Data, &event)
		if err != nil && meta.NumDelivered > opt.MaxParseRetries {
			msg.Term()
			log.Warn("message reached MAX_UNMARSHAL_RETRIES")
			log.Error("failed to unmarshall event", slog.Any("error", err))
			return
		}

		if retry := err != nil; retry {
			msg.NakWithDelay(time.Duration(meta.NumDelivered) * opt.RetryDelay)
			return
		}

		if meta.NumDelivered > opt.MaxHandlerRetries {
			msg.Term()
			log.Warn("message reached MAX_HANDLER_RETRIES", slog.String("id", event.EventId))
			return
		}

		// execute callback and deliver event.
		err = handler(events.CreateContext(opt.HandlerBaseContext, &event), event)
		if err != nil {
			msg.NakWithDelay(time.Duration(meta.NumDelivered) * opt.RetryDelay)
			log.Error("event handling error", slog.String("id", event.EventId), slog.Any("error", err))
			return
		}

		// TODO: checkout exactly once semantics, and double Ack (msg.AckSync)
		// https://docs.nats.io/using-nats/developer/develop_jetstream/model_deep_dive#exactly-once-semantics
		err = msg.Ack()
		if err != nil {
			log.Error("message ACK failed", slog.String("id", event.EventId), slog.Any("error", err))
		}
	}

	consumer, err := self.configureConsumer(sub, queueName)
	if err != nil {
		return fmt.Errorf("consumer configuration failed %w", err)
	}

	// Queue subscription https://docs.nats.io/nats-concepts/core-nats/queue
	// Allows scaling consumers horizontally by load balancing messages across replicas with same queueName.
	_, err = self.js.QueueSubscribe(sub, queueName, callback,
		nats.Bind(consumer.Stream, consumer.Name),
		nats.ManualAck(),
	)
	if err != nil {
		return err
	}

	log.Info("subscription successful", slog.String("group", queueName), slog.String("subject", sub))
	return nil
}
