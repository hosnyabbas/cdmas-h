package main

import (
	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/validator"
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
