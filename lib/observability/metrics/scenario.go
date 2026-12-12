package metrics

import (
	"time"
)

func (m *Registry) RecordScenario(scenario, outcome string, elapsed time.Duration) {
	m.scenarioOperations.WithLabelValues(scenario, outcome).Inc()
	m.scenarioDuration.WithLabelValues(scenario, outcome).Observe(elapsed.Seconds())
}

func RecordScenario(scenario, outcome string, elapsed time.Duration) {
	Default.RecordScenario(scenario, outcome, elapsed)
}
