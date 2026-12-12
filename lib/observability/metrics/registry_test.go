package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRegistriesAreIsolated(t *testing.T) {
	first, second := New(), New()
	first.RecordScenario("login", "success", time.Second)
	read := func(reg *Registry) string {
		response := httptest.NewRecorder()
		reg.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
		return response.Body.String()
	}
	if !strings.Contains(read(first), `aura_scenario_operations_total{outcome="success",scenario="login"} 1`) {
		t.Fatal("first registry missing scenario")
	}
	if strings.Contains(read(second), `aura_scenario_operations_total{outcome="success",scenario="login"}`) {
		t.Fatal("metrics leaked between registries")
	}
}
