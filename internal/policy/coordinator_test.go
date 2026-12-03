package policy

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func TestCoordinatorPolicy(t *testing.T) {

	p := &Policies{

		Coordinator: CoordinatorPolicy{

			MissionRules: map[string]MissionRule{

				"evacuation": {
					Allowed: []string{
						"EvacuationManagement",
					},
					Forbidden: []string{
						"MedicalManagement",
					},
				},
			},
		},
	}

	engine := NewEngine(p)

	intent := llm.ReorganizationIntent{

		Coordinator: "MedicalManagement",
	}

	err := engine.ValidateCoordinator(
		intent,
		"evacuation",
	)

	if err == nil {

		t.Error(
			"expected coordinator policy violation",
		)
	}
}
