package xa

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	mysqldriver "github.com/go-sql-driver/mysql"
)

type finishClient struct {
	mysql.TransactionalClient
	err     error
	queryID string
}

func (c *finishClient) ExecContext(_ context.Context, queryID, _ string, _ ...any) (sql.Result, error) {
	c.queryID = queryID
	return nil, c.err
}

func TestRollbackIsIdempotentWhenXIDIsAbsent(t *testing.T) {
	xid := XID{GlobalID: "550e8400-e29b-41d4-a716-446655440000", Branch: "user"}
	client := &finishClient{err: &mysqldriver.MySQLError{Number: 1397, Message: "XAER_NOTA"}}
	manager := NewManager(client)
	if err := manager.Rollback(context.Background(), xid); err != nil {
		t.Fatalf("rollback absent branch: %v", err)
	}
	if client.queryID != "xa.rollback" {
		t.Fatalf("query ID = %q", client.queryID)
	}
	if err := manager.Commit(context.Background(), xid); !errors.Is(err, ErrXIDNotFound) {
		t.Fatalf("commit absent branch = %v, want ErrXIDNotFound", err)
	}
}

func TestRollbackStillReportsOtherErrors(t *testing.T) {
	xid := XID{GlobalID: "550e8400-e29b-41d4-a716-446655440000", Branch: "user"}
	want := errors.New("database unavailable")
	manager := NewManager(&finishClient{err: want})
	if err := manager.Rollback(context.Background(), xid); !errors.Is(err, want) {
		t.Fatalf("rollback error = %v, want %v", err, want)
	}
}
