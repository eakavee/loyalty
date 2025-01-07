package nats

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/oolio-group/pkg/eventstreaming/options"

	"github.com/nats-io/nats.go"
)

/*
	type EventBroker interface {
		Init(clientID string) error
		Publish(ctx context.Context, data events.Message)
		Subscribe(sub string, group string, cb events.MsgHandler)
		Shutdown()
	}
*/
type broker struct {
	conn     *nats.Conn
	clientID string
	servers  []string
	logger   slog.Logger
	js       nats.JetStreamContext
	options  options.Options
	drainCh  chan struct{}
}

func NewBroker(logger *slog.Logger, servers []string, opt ...options.OptionFn) *broker {
	return &broker{
		logger:  *logger.With(slog.String("broker", "nats")),
		servers: servers,
		options: options.New(opt...),
	}
}

// Create connection to NATS cluster. If `servers` are not provided, DefaultURL is used
func (self *broker) Init(clientID string) (err error) {
	if len(self.servers) == 0 {
		return errors.New("no servers provided to connect")
	}

	self.clientID = clientID
	self.drainCh = make(chan struct{})

	log := self.logger.With(
		slog.String("operation", "init"),
		slog.Any("servers", self.servers),
	)

	// NATS client by default re connects automatically.
	// self.reconnectHandler will be called in these events
	self.conn, err = nats.Connect(
		strings.Join(self.servers, ", "),
		nats.DisconnectErrHandler(self.disconnectErrHandler),
		nats.ReconnectHandler(self.reconnectHandler),
		nats.ClosedHandler(self.closedHandler),
		nats.ErrorHandler(self.errorHandler),
		nats.DiscoveredServersHandler(self.discoveryHandler))
	if err != nil {
		log.Warn("connection failed")
		return err
	}

	// TODO: figure out tweaks in Jetstream options
	self.js, err = self.conn.JetStream()
	if err != nil {
		log.Warn("error creating jetstream context")
		return err
	}

	log.Info("initialized connection")
	return nil
}

func (self *broker) Shutdown() {
	log := self.logger.With(slog.String("operation", "shutdown"))
	if self.conn == nil {
		log.Warn("tried to shutdown uninitialized event broker")
		return
	}

	err := self.conn.Drain()
	if err != nil {
		log.Error("error while draining connections", slog.Any("error", err))
		self.conn.Close()
	}

	// wait for the async drain to complete
	<-self.drainCh
	close(self.drainCh)
	log.Info("nats shutdown completed")
}

// TODO: try to remove this function
func (self *broker) GetJetStream() (nats.JetStreamContext, error) {
	return self.conn.JetStream()
}

// Connection closed, this can happen unexpectedly or during the Shutdown proceess
// Unblocks drain process in shutdown pipeline
func (self *broker) closedHandler(_ *nats.Conn) {
	self.logger.Warn("client closed")
	self.drainCh <- struct{}{}
}

// Useful for logging disconnection reasons
func (self *broker) disconnectErrHandler(_ *nats.Conn, err error) {
	if err == nil {
		self.logger.Error("client disconnected: ", slog.Any("error", err))
		return
	}
	self.logger.Warn("client disconnected without any error")
}

// Nats client will reconnect automatically unless instructed otherwise.
func (self *broker) reconnectHandler(_ *nats.Conn) {
	self.logger.Warn("client reconnected")
}

// Handle any errors caused during operations
// Examples: slow consumer, drain timeouts, and consumer or subject issues
func (self *broker) errorHandler(_ *nats.Conn, _ *nats.Subscription, err error) {
	self.logger.Error("nats error ", slog.Any("error", err))
}

// Log newly discovered servers when in cluster mode
func (self *broker) discoveryHandler(nc *nats.Conn) {
	self.logger.Info("Known servers: " + strings.Join(self.conn.Servers(), ", "))
	self.logger.Info("Discovered servers: " + strings.Join(nc.DiscoveredServers(), ", "))
}
