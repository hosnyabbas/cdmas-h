package intelligence

import (
	"encoding/json"
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/config"

	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/situation"
	"github.com/hosnyabbas/cdmas-h/internal/validator"
)

type OrganizationService struct {
	LLM llm.Client

	AvailableDomains []string

	AvailableRoles []string

	DomainRegistry *config.DomainRegistry

	AgentRegistry *config.AgentRegistry
}

func NewOrganizationService(
	client llm.Client,
	domains []string,
	roles []string,
	domainRegistry *config.DomainRegistry,
	agentRegistry *config.AgentRegistry,
) *OrganizationService {

	return &OrganizationService{

		LLM: client,

		AvailableDomains: domains,

		AvailableRoles: roles,

		DomainRegistry: domainRegistry,

		AgentRegistry: agentRegistry,
	}
}

func (s *OrganizationService) GenerateOrganization(
	sit *situation.Situation,
) (hierarchy.Hierarchy, llm.OrganizationProposal, error) {

	prompt := llm.BuildSituationPrompt(
		sit,
		s.AvailableDomains,
		s.AvailableRoles,
	)

	response, err := s.LLM.Generate(prompt)

	if err != nil {

		return hierarchy.Hierarchy{}, llm.OrganizationProposal{}, err
	}

	var proposal llm.OrganizationProposal

	err = json.Unmarshal(
		[]byte(response),
		&proposal,
	)

	if err != nil {

		return hierarchy.Hierarchy{}, proposal, err
	}

	// Trusted OIE pipeline

	validator.NormalizeRoles(
		&proposal,
		s.AgentRegistry,
	)
fmt.Printf("After NormalizeRoles: %+v\n", proposal.RequiredRoles)
	repairs :=
		validator.RepairProposal(
			&proposal,
		)

	fmt.Println(
		"OIE repairs:",
		repairs,
	)

	fmt.Println("OIE: starting validation")
	
	err =
		validator.ValidateProposal(
			proposal,
			s.DomainRegistry,
			s.AgentRegistry,
		)

	if err != nil {

		return hierarchy.Hierarchy{}, proposal, fmt.Errorf(
			"OIE proposal rejected: %w",
			err,
		)
	}

   fmt.Println("OIE: validation passed")


   fmt.Println("OIE: generating hierarchy")

	h :=
		hierarchy.GenerateHierarchy(
			proposal,
			s.AgentRegistry,
		)

   fmt.Println("OIE: hierarchy generated")

	return h, proposal, nil
}
