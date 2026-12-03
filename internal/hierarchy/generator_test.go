package hierarchy

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func TestGenerateHierarchy(t *testing.T) {

	agentCfg := &config.AgentsConfig{
		Agents: []config.Agent{

			{
				ID:     "FM001",
				Name:   "Fire Detection Agent",
				Domain: "FireManagement",
				Role:   "WildfireDetectionAgent",
			},

			{
				ID:     "FM002",
				Name:   "Fire Suppression Agent",
				Domain: "FireManagement",
				Role:   "FireSuppressionAgent",
			},

			{
				ID:     "EV001",
				Name:   "Evacuation Coordinator",
				Domain: "EvacuationManagement",
				Role:   "EvacuationCoordinator",
			},

			{
				ID:     "MD001",
				Name:   "Emergency Medical Agent",
				Domain: "MedicalManagement",
				Role:   "FirstAider",
			},
		},
	}

	agentRegistry := config.NewAgentRegistry(agentCfg)

	proposal := llm.OrganizationProposal{

		Mission: "Detect wildfire and coordinate evacuation",

		RequiredDomains: []string{
			"FireManagement",
			"EvacuationManagement",
		},

		CoordinatorDomain: "EvacuationManagement",
	}

	h := GenerateHierarchy(
		proposal,
		agentRegistry,
	)

	// Check mission

	if h.Mission != proposal.Mission {

		t.Fatalf(
			"wrong mission: %s",
			h.Mission,
		)
	}

	// Check number of domains

	if len(h.Nodes) != 2 {

		t.Fatalf(
			"expected 2 hierarchy nodes, got %d",
			len(h.Nodes),
		)
	}

	foundFire := false
	foundEvac := false

	for _, node := range h.Nodes {

		switch node.Domain {

		case "FireManagement":

			foundFire = true

			if len(node.Agents) != 2 {

				t.Fatalf(
					"expected 2 fire agents, got %d",
					len(node.Agents),
				)
			}

		case "EvacuationManagement":

			foundEvac = true

			if !node.Coordinator {

				t.Fatal(
					"EvacuationManagement should be coordinator",
				)
			}

			if len(node.Agents) != 1 {

				t.Fatalf(
					"expected 1 evacuation agent, got %d",
					len(node.Agents),
				)
			}
		}
	}

	if !foundFire {

		t.Fatal(
			"FireManagement domain missing",
		)
	}

	if !foundEvac {

		t.Fatal(
			"EvacuationManagement domain missing",
		)
	}

}
