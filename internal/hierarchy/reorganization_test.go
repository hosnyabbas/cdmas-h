package hierarchy

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/policy"
)

func testPolicies() *policy.Policies {

	return &policy.Policies{}
}
func TestApplyReorganization_ActivateDomain(t *testing.T) {

	// Initial hierarchy
	h := Hierarchy{
		Mission: "Wildfire evacuation",
		Nodes: []Node{
			{
				Domain: "FireManagement",
			},
			{
				Domain:      "EvacuationManagement",
				Coordinator: true,
			},
		},
	}

	// Agent registry
	registry := &config.AgentRegistry{}
	bus := events.NewBus()
	intent := llm.ReorganizationIntent{
		ActivateDomains: []string{
			"MedicalManagement",
		},
		RequiredRoles: []llm.RoleAssignment{
			{
				RoleName: "FirstAider",
				Domain:   "MedicalManagement",
			},
		},
		Coordinator: "EvacuationManagement",
	}

	ApplyReorganization(
		&h,
		intent,
		registry,
		testPolicies(),
		bus,
		"test-mission",
	)

	found := false

	for _, node := range h.Nodes {

		if node.Domain == "MedicalManagement" {
			found = true
		}
	}

	if !found {
		t.Error(
			"MedicalManagement was not activated",
		)
	}
}

func TestApplyReorganization_DeactivateDomain(t *testing.T) {

	h := Hierarchy{
		Mission: "Wildfire evacuation",
		Nodes: []Node{
			{
				Domain: "FireManagement",
			},
			{
				Domain:      "EvacuationManagement",
				Coordinator: true,
			},
		},
	}

	registry := &config.AgentRegistry{}
	bus := events.NewBus()
	intent := llm.ReorganizationIntent{
		DeactivateDomains: []string{
			"FireManagement",
		},
		Coordinator: "EvacuationManagement",
	}

	ApplyReorganization(
		&h,
		intent,
		registry,
		testPolicies(),
		bus,
		"test-mission",
	)

	for _, node := range h.Nodes {

		if node.Domain == "FireManagement" {

			t.Error(
				"FireManagement was not removed",
			)
		}
	}

}
func TestApplyReorganization_ActivateDomainWithAgents(t *testing.T) {

	h := Hierarchy{
		Mission: "Wildfire evacuation",
		Nodes: []Node{
			{
				Domain: "FireManagement",
			},
			{
				Domain:      "EvacuationManagement",
				Coordinator: true,
			},
		},
	}

	// Build real agent registry
	registry := config.NewAgentRegistry(
		&config.AgentsConfig{
			Agents: []config.Agent{

				{
					ID:     "MD001",
					Name:   "Emergency Medical Agent",
					Domain: "MedicalManagement",
					Role:   "FirstAider",
				},

				{
					ID:     "MD002",
					Name:   "Medical Transport Agent",
					Domain: "MedicalManagement",
					Role:   "AmbulanceCoordinator",
				},
			},
		},
	)
	bus := events.NewBus()
	intent := llm.ReorganizationIntent{

		ActivateDomains: []string{
			"MedicalManagement",
		},

		RequiredRoles: []llm.RoleAssignment{

			{
				RoleName: "FirstAider",
				Domain:   "MedicalManagement",
			},

			{
				RoleName: "AmbulanceCoordinator",
				Domain:   "MedicalManagement",
			},
		},

		Coordinator: "EvacuationManagement",
	}

	ApplyReorganization(
		&h,
		intent,
		registry,
		testPolicies(),
		bus,
		"test-mission",
	)

	var medicalNode *Node

	for i := range h.Nodes {

		if h.Nodes[i].Domain == "MedicalManagement" {

			medicalNode = &h.Nodes[i]
		}
	}

	if medicalNode == nil {

		t.Fatal(
			"MedicalManagement was not activated",
		)
	}

	if len(medicalNode.Agents) != 2 {

		t.Fatalf(
			"expected 2 medical agents, got %d",
			len(medicalNode.Agents),
		)
	}

}
