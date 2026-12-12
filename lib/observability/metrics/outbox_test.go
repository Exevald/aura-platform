package metrics

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
)

type outboxClient struct {
	mysql.ClientContext
	created time.Time
	err     error
}

func (c outboxClient) GetContext(_ context.Context, _ string, dest any, _ string, _ ...any) error {
	if c.err != nil {
		return c.err
	}
	*dest.(*time.Time) = c.created
	return nil
}

func TestOutboxAge(t *testing.T) {
	if got := outboxAge(outboxClient{err: sql.ErrNoRows}); got != 0 {
		t.Fatalf("empty outbox age = %v", got)
	}
	if got := outboxAge(outboxClient{err: errors.New("database unavailable")}); got != -1 {
		t.Fatalf("failed probe age = %v", got)
	}
	if got := outboxAge(outboxClient{created: time.Now().Add(-2 * time.Minute)}); got < 119 || got > 121 {
		t.Fatalf("pending event age = %v", got)
	}
}
