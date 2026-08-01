package metrics

import (
	"sync"
	"time"
)

type ReorganizationMetrics struct {

	mu sync.Mutex

	Requests int

	Successful int

	Repairs int

	Retries int

	TotalLLMTime time.Duration

	TotalValidationTime time.Duration

	TotalGovernanceTime time.Duration

	TotalHierarchyUpdateTime time.Duration

	TotalDuration time.Duration
}


func NewReorganizationMetrics() *ReorganizationMetrics {

	return &ReorganizationMetrics{}

}


func (m *ReorganizationMetrics) RecordSuccess(
	duration time.Duration,
) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.Successful++
	m.TotalDuration += duration
}


func (m *ReorganizationMetrics) RecordRepair() {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.Repairs++

}


func (m *ReorganizationMetrics) Report() map[string]interface{} {

	m.mu.Lock()
	defer m.mu.Unlock()

	report := make(
		map[string]interface{},
	)

	report["successful_reorganizations"] =
		m.Successful

	report["repairs"] =
		m.Repairs

	if m.Successful > 0 {

		report["average_reorganization_time"] =
			m.TotalDuration /
				time.Duration(m.Successful)

	}

	return report
}