package metrics

import (
	"sync"
	"time"
)

type PlannerMetrics struct {
	mu sync.Mutex

	TotalRequests int

	SuccessfulPlans int

	FirstPassAccepted int

	RepairedProposals int

	RetryCount int

	TotalPlanningTime time.Duration
}

func NewPlannerMetrics() *PlannerMetrics {

	return &PlannerMetrics{}

}

func (m *PlannerMetrics) RecordRequest() {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalRequests++

}

func (m *PlannerMetrics) RecordSuccess(
	duration time.Duration,
) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.SuccessfulPlans++

	m.TotalPlanningTime += duration

}

func (m *PlannerMetrics) RecordFirstPassAcceptance() {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.FirstPassAccepted++

}

func (m *PlannerMetrics) RecordRepair() {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RepairedProposals++

}

func (m *PlannerMetrics) RecordRetry() {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RetryCount++
}

func (m *PlannerMetrics) Report() map[string]interface{} {

	m.mu.Lock()
	defer m.mu.Unlock()

	report := make(
		map[string]interface{},
	)

	if m.TotalRequests > 0 {

		report["first_pass_acceptance_rate"] =
			float64(m.FirstPassAccepted) /
				float64(m.TotalRequests)

		report["repair_rate"] =
			float64(m.RepairedProposals) /
				float64(m.TotalRequests)

		report["retry_rate"] =
			float64(m.RetryCount) /
				float64(m.TotalRequests)

		report["planning_success_rate"] =
			float64(m.SuccessfulPlans) /
				float64(m.TotalRequests)

	}

	if m.SuccessfulPlans > 0 {

		report["average_planning_time"] =
			m.TotalPlanningTime /
				time.Duration(m.SuccessfulPlans)

	}

	return report
}
