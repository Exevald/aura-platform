package main

import (
	"log/slog"

	"github.com/distributed-programming-2026/lib/observability/metrics"
	"github.com/distributed-programming-2026/lib/observability/middleware/messaging"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event/outbox"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"

	domainevent "github.com/distributed-programming-2026/lib/event"
	"github.com/distributed-programming-2026/lib/xa"

	"auth/internal/auth/config"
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
