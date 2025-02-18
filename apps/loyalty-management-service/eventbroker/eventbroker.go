package eventbroker

import (
	"log/slog"
	"os"
	"sync"

	"github.com/oolio-group/pkg/eventstreaming"
	"github.com/oolio-group/pkg/eventstreaming/nats"
)

var (
	instance eventstreaming.EventBroker
	once     sync.Once
)

func GetEventBroker() eventstreaming.EventBroker {
	eventBrokerUrl := os.Getenv("EVENT_BROKER_URL")
	if eventBrokerUrl == "" {
		return nil
	}

	once.Do(func() {
		instance = nats.NewBroker(slog.Default(), []string{eventBrokerUrl})
	})

	return instance
}

func Init() (eventstreaming.EventBroker, error) {
	instance := GetEventBroker()
	err := instance.Init("Loyalty")
	if err != nil {
		slog.Error("Could not initialize event broker", "error", err)
		return nil, err
	}
	return instance, nil
}
