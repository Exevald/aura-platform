package main

import (
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event/inbox"
	"github.com/distributed-programming-2026/go-sdk/pkg/event/outbox"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/distributed-programming-2026/lib/observability/metrics"
	"github.com/distributed-programming-2026/lib/observability/middleware/messaging"

	domainevent "github.com/distributed-programming-2026/lib/event"
	"github.com/distributed-programming-2026/lib/xa"

	"access/internal/access/app"
	"access/internal/access/config"
	eventhandler "access/internal/access/infra/handlers/events"
)

func newDispatcher(logger *slog.Logger, conf config.Env, db *database, connection amqp.Connection) (event.Dispatcher, *outbox.Relay, error) {
	producer := connection.Producer(domainevent.DomainExchange(), nil, nil)
	transport, err := eventamqp.NewDispatcher(messaging.Producer(producer))
	if err != nil {
		return nil, nil, err
	}

	metrics.RegisterOutboxAge(db.connector.TransactionalClient())
	return outbox.Decorate(
		event.ChainDispatcher(transport, event.DispatcherLogging(logger), metrics.EventDispatcher(), messaging.Publisher()),
		xa.NewContextualUnitOfWork(uow.NewLockableUnitOfWork(db.unit)),
		outbox.Config{
			Transport:   "rabbitmq",
			BatchSize:   conf.Relay.BatchSize,
			LockTimeout: conf.Relay.LockTimeout,
		},
	)
}

func newMessageHandler(logger *slog.Logger, conf config.Env, db *database, svc app.ModuleAccessService) (amqp.Handler, error) {
	handler, _, err := inbox.Decorate(eventhandler.NewHandler(svc), db.unit, inbox.Config{Consumer: conf.AMQP.Queue})
	if err != nil {
		return nil, err
	}
	return messaging.NewHandler(event.ChainHandler(handler, event.HandlerLogging(logger), metrics.EventHandler()))
}
