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
	router.Get("/api/items/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	router.Get("/api/fail", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	router.Handle("/metrics", Handler())

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/items/secret-id", http.NoBody))
	if response.Code != http.StatusTeapot {
		t.Fatalf("status = %d", response.Code)
	}
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/fail", http.NoBody))

	metricsResponse := httptest.NewRecorder()
	router.ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d", metricsResponse.Code)
	}
	body := metricsResponse.Body.String()
	if !strings.Contains(body, `aura_http_requests_total{method="GET",route="/api/items/{id}",status="418",surface="api"} 1`) {
		t.Fatal("request was not recorded using the route pattern and status")
	}
	if !strings.Contains(body, `aura_http_request_duration_seconds_bucket{method="GET",route="/api/items/{id}",status_class="success",surface="api",le="2"} 1`) {
		t.Fatal("HTTP SLO bucket or bounded labels are missing")
	}
	if !strings.Contains(body, `aura_http_request_duration_seconds_count{method="GET",route="/api/fail",status_class="error",surface="api"} 1`) {
		t.Fatal("5xx response was not separated from successful latency")
	}
	if strings.Contains(body, "secret-id") || strings.Contains(body, `route="/metrics"`) {
		t.Fatal("metrics include a raw path or the scrape endpoint")
	}
}
