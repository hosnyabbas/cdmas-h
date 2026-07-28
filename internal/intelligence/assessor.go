package intelligence

import "github.com/hosny/CDHMAS/internal/events"

// Assessor evaluates operational events and determines whether they require
// organizational reasoning.
type Assessor interface {
	Assess(events.Event) AssessmentResult
}
