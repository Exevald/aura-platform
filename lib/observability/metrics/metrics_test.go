package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHTTPUsesRoutePatternAndStatus(t *testing.T) {
	router := chi.NewRouter()
	router.Use(HTTP)
	router.Get("/items/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	router.Handle("/metrics", Handler())

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/items/secret-id", http.NoBody))
	if response.Code != http.StatusTeapot {
		t.Fatalf("status = %d", response.Code)
	}

	metricsResponse := httptest.NewRecorder()
	router.ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d", metricsResponse.Code)
	}
	body := metricsResponse.Body.String()
	if !strings.Contains(body, `aura_http_requests_total{method="GET",route="/items/{id}",status="418"} 1`) {
		t.Fatal("request was not recorded using the route pattern and status")
	}
	if strings.Contains(body, "secret-id") || strings.Contains(body, `route="/metrics"`) {
		t.Fatal("metrics include a raw path or the scrape endpoint")
	}
}
