package metrics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
)

func TestEventMiddlewarePreservesFailure(t *testing.T) {
	want := errors.New("delivery failed")
	handler := EventHandler()(event.HandlerFunc(func(context.Context, event.Envelope) error { return want }))
	if err := handler.Handle(context.Background(), event.Envelope{}); !errors.Is(err, want) {
		t.Fatalf("handler error = %v", err)
	}

	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	if !strings.Contains(response.Body.String(), `aura_event_operations_total{operation="handle",outcome="error"} 1`) {
		t.Fatal("failed event was not counted")
	}
}
