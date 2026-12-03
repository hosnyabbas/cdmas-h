package intelligence

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/validator"
)

type DecisionEngine struct {
	LLM llm.Client

	DomainRegistry *config.DomainRegistry

	AgentRegistry *config.AgentRegistry
}

func NewDecisionEngine(
	client llm.Client,
	domains *config.DomainRegistry,
	agents *config.AgentRegistry,
) *DecisionEngine {

	return &DecisionEngine{

		LLM: client,

		DomainRegistry: domains,

		AgentRegistry: agents,
	}
}

func (d *DecisionEngine) Evaluate(
	prompt string,
) (*llm.OrganizationProposal, error) {

	response, err :=
		d.LLM.Generate(prompt)

	if err != nil {

		return nil, err
	}

	proposal, err :=
		llm.ParseOrganizationProposal(response)

	if err != nil {

		return nil, err
	}

	err =
		validator.ValidateProposal(
			*proposal,
			d.DomainRegistry,
			d.AgentRegistry,
		)

	if err != nil {

		return nil, fmt.Errorf(
			"proposal rejected: %w",
			err,
		)
	}

	return proposal, nil
}
