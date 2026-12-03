package main

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/blockchain"
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/policy"
	"github.com/hosnyabbas/cdmas-h/internal/reorganization"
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
