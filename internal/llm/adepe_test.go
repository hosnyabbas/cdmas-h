package llm_test

import (
	"strings"
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/situation"
)

func TestBuildSituationPrompt(t *testing.T) {

	s := &situation.Situation{
		ID: "sit-001",

		MissionID: "mission-001",

		Type: "ExplosionDetected",

		Description: "Explosion detected in industrial infrastructure",

		Severity: "HIGH",

		AffectedDomains: []string{
			"EnergyManagement",
			"HealthcareManagement",
			"TransportationManagement",
		},
	}

	prompt := llm.BuildSituationPrompt(
		s,

		[]string{
			"EnergyManagement",
			"HealthcareManagement",
			"TransportationManagement",
			"EmergencyManagement",
		},

		[]string{
			"CoordinatorAgent",
			"MedicalAgent",
			"TransportAgent",
		},
	)

	required := []string{
		"ExplosionDetected",
		"HIGH",
		"EnergyManagement",
		"required_domains",
		"estimated_agents",
	}

	for _, value := range required {

		if !strings.Contains(prompt, value) {

			t.Fatalf(
				"prompt does not contain %s",
				value,
			)
		}
	}
}
