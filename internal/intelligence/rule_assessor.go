package intelligence

import "github.com/hosny/CDHMAS/internal/events"

type RuleAssessor struct{}

func NewRuleAssessor() *RuleAssessor {
	return &RuleAssessor{}
}

func (r *RuleAssessor) Assess(e events.Event) AssessmentResult {

	result := AssessmentResult{
		Action: Ignore,
		Event:  e,
	}

	switch e.Type {

	case events.ExplosionDetected:

		result.Action = Escalate
		result.Reason = "Explosion may affect multiple domains."
		result.AffectedDomains = []string{
			"EmergencyManagement",
			"HealthcareManagement",
			"TransportationManagement",
		}

	case events.FireDetected:

		result.Action = Escalate
		result.Reason = "Fire may require cross-domain coordination."
		result.AffectedDomains = []string{
			"FireManagement",
			"EvacuationManagement",
		}

	case events.PowerOutageDetected:

		result.Action = LocalHandling
		result.Reason = "Initial handling by EnergyManagement."

	default:

		result.Action = Ignore
		result.Reason = "No organizational action required."
	}

	return result
}