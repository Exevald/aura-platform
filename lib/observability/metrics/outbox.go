package metrics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/prometheus/client_golang/prometheus"
)

func (m *Registry) RegisterOutboxAge(client mysql.ClientContext) {
	m.outboxOnce.Do(func() {
		m.registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Namespace: namespaceAura, Subsystem: "outbox", Name: "oldest_age_seconds",
			Help: "Age of the earliest pending outbox event in seconds; -1 if the database query failed.",
		}, func() float64 { return outboxAge(client) }))
	})
}

func RegisterOutboxAge(client mysql.ClientContext) {
	Default.RegisterOutboxAge(client)
}

func outboxAge(client mysql.ClientContext) float64 {
	const query = `
		SELECT 
		    created_at 
		FROM event_outbox 
		WHERE transport = ? AND published_at IS NULL 
		ORDER BY id LIMIT 1
	`
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var created time.Time
	err := client.GetContext(ctx, "observability.outbox.oldest", &created, query, "rabbitmq")
	if errors.Is(err, sql.ErrNoRows) {
		return 0
	}
	if err != nil {
		return -1
	}
	return max(0, time.Since(created).Seconds())
}
