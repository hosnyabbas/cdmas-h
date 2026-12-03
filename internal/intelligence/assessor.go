package intelligence

import "github.com/hosnyabbas/cdmas-h/internal/events"

// Assessor evaluates operational events and determines whether they require
// organizational reasoning.
type Assessor interface {
	Assess(events.Event) AssessmentResult
}
