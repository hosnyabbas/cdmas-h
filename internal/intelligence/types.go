package intelligence

import "github.com/hosny/CDHMAS/internal/events"

// AssessmentAction defines the outcome of event assessment.
type AssessmentAction int

const (
	Ignore AssessmentAction = iota
	LocalHandling
	Escalate
)

// AssessmentResult is the output of the Event Assessment stage.
type AssessmentResult struct {
	Action AssessmentAction

	Reason string

	AffectedDomains []string

	Event events.Event
}
