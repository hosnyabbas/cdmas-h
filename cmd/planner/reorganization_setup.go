package main

import (
	"fmt"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/policy"
	"github.com/hosny/CDHMAS/internal/reorganization"
)

func SetupReorganization(
	client llm.Client,
	campaign string,
	treEnabled bool,
	hier hierarchy.Hierarchy,
	domainRegistry *config.DomainRegistry,
	agentRegistry *config.AgentRegistry,
	policies *policy.Policies,
	policyEngine *policy.Engine,
	governance blockchain.Governance,
	eventBus *events.Bus,
	outcomes *events.OutcomeRegistry,
	missionID string,
) *reorganization.Subscriber {

	service := &reorganization.Service{
		Client:            client,
		FeedbackGenerator: &reorganization.SemanticFeedbackGenerator{},
		Campaign:          campaign,
		TREEnabled:        treEnabled,

		Hierarchy: &hier,

		DomainRegistry: domainRegistry,
		AgentRegistry:  agentRegistry,

		Policies:     policies,
		PolicyEngine: policyEngine,

		Governance: governance,
		EventBus:   eventBus,
		Outcomes:   outcomes,

		MissionID: missionID,
	}

	subscriber := reorganization.NewSubscriber(
		eventBus,
		service,
	)

	subscriber.Start()

	fmt.Println("✓ Reorganization subscriber started")

	return subscriber
}
