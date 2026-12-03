package hierarchy_test

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/policy"
	"github.com/hosnyabbas/cdmas-h/internal/validator"
)

func testPolicies() *policy.Policies {
	return &policy.Policies{}
}
func TestCDHMASEndToEndReorganization(t *testing.T) {

	//--------------------------------------------------
	// 1. Create domain registry
	//--------------------------------------------------

	domainCfg := &config.DomainsConfig{
		Domains: []config.Domain{

			{
				ID: "FireManagement",
			},

			{
				ID: "EvacuationManagement",
			},

			{
				ID: "MedicalManagement",
			},
		},
	}

	domainRegistry :=
		config.NewDomainRegistry(domainCfg)

	//--------------------------------------------------
	// 2. Create agent registry
	//--------------------------------------------------

	agentCfg := &config.AgentsConfig{

		Agents: []config.Agent{

			{
				ID:     "FM001",
				Name:   "Fire Detection Agent",
				Domain: "FireManagement",
				Role:   "WildfireDetectionAgent",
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

			{
				ID:     "MD002",
				Name:   "Medical Transport Agent",
				Domain: "MedicalManagement",
				Role:   "AmbulanceCoordinator",
			},
		},
	}

	agentRegistry :=
		config.NewAgentRegistry(agentCfg)

	//--------------------------------------------------
	// 3. Initial LLM organization proposal
	//--------------------------------------------------

	proposal := llm.OrganizationProposal{

		Mission: "Detect wildfire and coordinate evacuation",

		Priority: "high",

		RequiredDomains: []string{
			"FireManagement",
			"EvacuationManagement",
		},

		CoordinatorDomain: "EvacuationManagement",

		RequiredRoles: []llm.RoleAssignment{

			{
				RoleName: "WildfireDetectionAgent",

				Domain: "FireManagement",
			},

			{
				RoleName: "EvacuationCoordinator",

				Domain: "EvacuationManagement",
			},
		},

		EstimatedAgents: 10,
	}

	err :=
		validator.ValidateProposal(
			proposal,
			domainRegistry,
			agentRegistry,
		)

	if err != nil {

		t.Fatal(err)
	}

	//--------------------------------------------------
	// 4. Generate initial hierarchy
	//--------------------------------------------------

	h :=
		hierarchy.GenerateHierarchy(
			proposal,
			agentRegistry,
		)

	if len(h.Nodes) != 2 {

		t.Fatalf(
			"expected 2 domains, got %d",
			len(h.Nodes),
		)
	}

	//--------------------------------------------------
	// 5. LLM Reorganization Intent
	//--------------------------------------------------

	intent := llm.ReorganizationIntent{

		Reason: "Several civilians injured, medical support required",

		Priority: "high",

		ActivateDomains: []string{
			"MedicalManagement",
		},

		RequiredRoles: []llm.RoleAssignment{

			{
				RoleName: "FirstAider",

				Domain: "MedicalManagement",
			},

			{
				RoleName: "AmbulanceCoordinator",

				Domain: "MedicalManagement",
			},
		},

		Coordinator: "EvacuationManagement",
	}

	err =
		validator.ValidateIntent(
			intent,
			domainRegistry,
		)

	if err != nil {

		t.Fatal(err)
	}

	//--------------------------------------------------
	// 6. Apply dynamic reorganization
	//--------------------------------------------------
	bus := events.NewBus()

	hierarchy.ApplyReorganization(
		&h,
		intent,
		agentRegistry,
		testPolicies(),
		bus,
		"test-mission",
	)

	//--------------------------------------------------
	// 7. Verify final hierarchy
	//--------------------------------------------------

	foundMedical :=
		false

	for _, node := range h.Nodes {

		if node.Domain == "MedicalManagement" {

			foundMedical = true

			if len(node.Agents) != 2 {

				t.Fatalf(
					"expected 2 medical agents, got %d",
					len(node.Agents),
				)
			}
		}
	}

	if !foundMedical {

		t.Fatal(
			"MedicalManagement was not added",
		)
	}

}
