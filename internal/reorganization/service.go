package reorganization

import (
	"encoding/json"
	"fmt"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/policy"
	"github.com/hosny/CDHMAS/internal/validator"
)

type Service struct {
	Client llm.Client

	Hierarchy *hierarchy.Hierarchy

	DomainRegistry *config.DomainRegistry

	AgentRegistry *config.AgentRegistry

	Policies *policy.Policies

	PolicyEngine *policy.Engine

	Contract *blockchain.OrganizationContract

	EventBus *events.Bus

	MissionID string
}

func (s *Service) HandleSituationUpdate(
	event events.Event,
) {

	fmt.Println(
		"Reorganization service received:",
		event.Type,
	)

	prompt := BuildPrompt(
		s.DomainRegistry.IDs(),
		s.AgentRegistry.Roles(),
		"",
		fmt.Sprintf(
			"%v",
			event.Payload,
		),
	)

	answer, err :=
		s.Client.Generate(prompt)

	if err != nil {

		fmt.Println(
			"LLM reorganization error:",
			err,
		)

		return
	}

	var intent llm.ReorganizationIntent

	err =
		json.Unmarshal(
			[]byte(answer),
			&intent,
		)

	if err != nil {

		fmt.Println(
			"Invalid reorganization JSON:",
			err,
		)

		return
	}

	fmt.Println(
		"Generated reorganization:",
		intent,
	)

	err = validator.ValidateIntent(
		intent,
		s.DomainRegistry,
	)

	if err != nil {

		fmt.Println(
			"Intent validation failed:",
			err,
		)

		return
	}

	fmt.Println(
		"✓ Reorganization intent validated",
	)

	err = s.PolicyEngine.ValidateOrganization(
		intent,
	)

	if err != nil {

		fmt.Println(
			"Organization policy rejected:",
			err,
		)

		return
	}

	err = s.PolicyEngine.ValidateCoordinator(
		intent,
		"Evacuation",
	)

	if err != nil {

		fmt.Println(
			"Coordinator policy rejected:",
			err,
		)

		return
	}

	err = s.PolicyEngine.ValidateActivation(
		intent,
	)

	if err != nil {

		fmt.Println(
			"Activation policy rejected:",
			err,
		)

		return
	}

	fmt.Println(
		"✓ Policy validation completed",
	)

	decision, err :=
		s.Contract.ApproveReorganization(
			blockchain.GovernanceRequest{

				MissionID: s.MissionID,

				Action: "DynamicReorganization",

				Proposal: intent,
			},
			intent,
		)

	if err != nil {

		fmt.Println(
			"Blockchain error:",
			err,
		)

		return
	}

	if !decision.Approved {

		fmt.Println(
			"Blockchain rejected reorganization",
		)

		return
	}

	fmt.Println(
		"✓ Blockchain approved:",
		decision.TransactionID,
	)

	err = hierarchy.ApplyReorganization(
		s.Hierarchy,
		intent,
		s.AgentRegistry,
		s.Policies,
		s.EventBus,
		s.MissionID,
	)

	if err != nil {

		fmt.Println(
			"Hierarchy update failed:",
			err,
		)

		return
	}

	fmt.Println(
		"✓ Hierarchy reorganized",
	)

}
