package validator

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func TestValidateProposalValid(t *testing.T) {

	domainCfg := &config.DomainsConfig{
		Domains: []config.Domain{
			{ID: "FireManagement"},
			{ID: "EvacuationManagement"},
		},
	}

	domainRegistry := config.NewDomainRegistry(domainCfg)

	agentCfg := &config.AgentsConfig{
		Agents: []config.Agent{

			{
				ID:     "FM001",
				Domain: "FireManagement",
				Role:   "WildfireDetectionAgent",
			},

			{
				ID:     "EV001",
				Domain: "EvacuationManagement",
				Role:   "EvacuationCoordinator",
			},
		},
	}

	agentRegistry := config.NewAgentRegistry(agentCfg)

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
				Domain:   "FireManagement",
			},

			{
				RoleName: "EvacuationCoordinator",
				Domain:   "EvacuationManagement",
			},
		},

		EstimatedAgents: 10,
	}

	err := ValidateProposal(
		proposal,
		domainRegistry,
		agentRegistry,
	)

	if err != nil {
		t.Fatalf(
			"expected valid proposal, got error: %v",
			err,
		)
	}
}

func TestValidateProposalUnknownDomain(t *testing.T) {

	domainRegistry := config.NewDomainRegistry(
		&config.DomainsConfig{
			Domains: []config.Domain{
				{ID: "FireManagement"},
			},
		},
	)

	agentRegistry := config.NewAgentRegistry(
		&config.AgentsConfig{
			Agents: []config.Agent{
				{
					ID:     "FM001",
					Domain: "FireManagement",
					Role:   "WildfireDetectionAgent",
				},
			},
		},
	)

	proposal := llm.OrganizationProposal{

		Mission: "Test mission",

		Priority: "high",

		RequiredDomains: []string{
			"UnknownDomain",
		},

		CoordinatorDomain: "UnknownDomain",

		RequiredRoles: []llm.RoleAssignment{
			{
				RoleName: "WildfireDetectionAgent",
				Domain:   "UnknownDomain",
			},
		},

		EstimatedAgents: 1,
	}

	err := ValidateProposal(
		proposal,
		domainRegistry,
		agentRegistry,
	)

	if err == nil {
		t.Fatal(
			"expected error for unknown domain",
		)
	}
}

func TestValidateProposalUnknownRole(t *testing.T) {

	domainRegistry := config.NewDomainRegistry(
		&config.DomainsConfig{
			Domains: []config.Domain{
				{ID: "FireManagement"},
			},
		},
	)

	agentRegistry := config.NewAgentRegistry(
		&config.AgentsConfig{
			Agents: []config.Agent{
				{
					ID:     "FM001",
					Domain: "FireManagement",
					Role:   "WildfireDetectionAgent",
				},
			},
		},
	)

	proposal := llm.OrganizationProposal{

		Mission: "Test mission",

		Priority: "high",

		RequiredDomains: []string{
			"FireManagement",
		},

		CoordinatorDomain: "FireManagement",

		RequiredRoles: []llm.RoleAssignment{
			{
				RoleName: "UnknownRole",
				Domain:   "FireManagement",
			},
		},

		EstimatedAgents: 1,
	}

	err := ValidateProposal(
		proposal,
		domainRegistry,
		agentRegistry,
	)

	if err == nil {
		t.Fatal(
			"expected error for unknown role",
		)
	}
}

func TestValidateProposalInvalidCoordinator(t *testing.T) {

	domainRegistry := config.NewDomainRegistry(
		&config.DomainsConfig{
			Domains: []config.Domain{
				{ID: "FireManagement"},
				{ID: "EvacuationManagement"},
			},
		},
	)

	agentRegistry := config.NewAgentRegistry(
		&config.AgentsConfig{
			Agents: []config.Agent{
				{
					ID:     "FM001",
					Domain: "FireManagement",
					Role:   "WildfireDetectionAgent",
				},
			},
		},
	)

	proposal := llm.OrganizationProposal{

		Mission: "Wildfire mission",

		Priority: "high",

		RequiredDomains: []string{
			"FireManagement",
		},

		CoordinatorDomain: "MedicalManagement",

		RequiredRoles: []llm.RoleAssignment{
			{
				RoleName: "WildfireDetectionAgent",
				Domain:   "FireManagement",
			},
		},

		EstimatedAgents: 1,
	}

	err := ValidateProposal(
		proposal,
		domainRegistry,
		agentRegistry,
	)

	if err == nil {
		t.Fatal(
			"expected invalid coordinator error",
		)
	}
}

func TestValidateProposalRoleDomainMismatch(t *testing.T) {

	domainRegistry := config.NewDomainRegistry(
		&config.DomainsConfig{
			Domains: []config.Domain{
				{ID: "FireManagement"},
				{ID: "EvacuationManagement"},
			},
		},
	)

	agentRegistry := config.NewAgentRegistry(
		&config.AgentsConfig{
			Agents: []config.Agent{
				{
					ID:     "FM001",
					Domain: "FireManagement",
					Role:   "WildfireDetectionAgent",
				},
			},
		},
	)

	proposal := llm.OrganizationProposal{

		Mission: "Wildfire mission",

		Priority: "high",

		RequiredDomains: []string{
			"FireManagement",
		},

		CoordinatorDomain: "FireManagement",

		RequiredRoles: []llm.RoleAssignment{
			{
				RoleName: "WildfireDetectionAgent",
				Domain:   "EvacuationManagement",
			},
		},

		EstimatedAgents: 1,
	}

	err := ValidateProposal(
		proposal,
		domainRegistry,
		agentRegistry,
	)

	if err == nil {
		t.Fatal(
			"expected role-domain mismatch error",
		)
	}
}
