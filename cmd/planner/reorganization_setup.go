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
	hier hierarchy.Hierarchy,
	domainRegistry *config.DomainRegistry,
	agentRegistry *config.AgentRegistry,
	policies *policy.Policies,
	policyEngine *policy.Engine,
	contract *blockchain.OrganizationContract,
	eventBus *events.Bus,
	missionID string,
) {

	service := &reorganization.Service{
		Client: client,

		Hierarchy: &hier,

		DomainRegistry: domainRegistry,
		AgentRegistry:  agentRegistry,

		Policies:     policies,
		PolicyEngine: policyEngine,

		Contract: contract,
		EventBus: eventBus,

		MissionID: missionID,
	}

	subscriber := reorganization.NewSubscriber(
		eventBus,
		service,
	)

	subscriber.Start()

	fmt.Println("✓ Reorganization subscriber started")
}
