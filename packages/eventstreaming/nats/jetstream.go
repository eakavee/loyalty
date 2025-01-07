package nats

import (
	"fmt"

	"github.com/nats-io/nats.go"
)

func (self *broker) configureConsumer(subject string, name string) (*nats.ConsumerInfo, error) {
	stream, err := self.js.StreamNameBySubject(subject)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve stream %w", err)
	}
	if stream == "" {
		return nil, fmt.Errorf("stream matching subject %s not found", subject)
	}

	// This will not overrite existing consumer
	// TODO: create consumers explicitly through infrastructure code (like streams) and bind them using js.Bind()
	// For all options see: https://docs.nats.io/nats-concepts/jetstream/consumers#configuration
	consumer, err := self.js.AddConsumer(stream, &nats.ConsumerConfig{
		Durable:        name,
		DeliverGroup:   name,
		DeliverSubject: nats.NewInbox(),
		DeliverPolicy:  nats.DeliverAllPolicy,
		FilterSubject:  subject,
		// https://docs.nats.io/using-nats/developer/develop_jetstream/model_deep_dive#acknowledgement-models
		AckPolicy:     nats.AckExplicitPolicy,
		AckWait:       self.options.HandlerTimeout,
		MaxDeliver:    int(self.options.MaxHandlerRetries + 1),
		ReplayPolicy:  nats.ReplayInstantPolicy,
		MaxAckPending: int(self.options.BatchSize),
		// TODO: configure backoff timings https://pkg.go.dev/github.com/nats-io/nats.go@v1.29.0#BackOff
	})
	return consumer, err
}
