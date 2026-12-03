package main

import (
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/validator"
)

func BuildHierarchy(
	proposal llm.OrganizationProposal,
	domainRegistry *config.DomainRegistry,
	agentRegistry *config.AgentRegistry,
) (hierarchy.Hierarchy, error) {
	//////////////////////////////////////////////////////
	hier := hierarchy.GenerateHierarchy(
		proposal,
		agentRegistry,
	)

	err := validator.ValidateHierarchy(
		hier,
		domainRegistry,
		agentRegistry,
	)
	if err != nil {
		return hier, err
	}

	hierarchy.Print(hier)
	/////////////////////////////////////////////////////
	return hier, nil

}
