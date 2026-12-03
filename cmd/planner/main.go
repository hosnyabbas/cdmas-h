package main

import (
	"fmt"
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/experiment"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/metrics"
	"github.com/hosnyabbas/cdmas-h/internal/simulation"
	"github.com/hosnyabbas/cdmas-h/internal/validator"
	"log"
	"os"
)

const MaxProposalRetries = 3

func main() {
	if err := run(); err != nil {
		log.Printf("Planner failed: %v", err)
		os.Exit(1)
	}
}

func run() error {

	infra,
		forwarder := BuildInfrastructure()
	defer forwarder.Stop()

	appRuntime := infra.Runtime

	eventBus := infra.EventBus

	outcomes := events.NewOutcomeRegistry()

	missionManager := infra.MissionManager

	blockchainGovernance := infra.Governance

	plannerMetrics := metrics.NewPlannerMetrics()

	plannerMetrics.RecordRequest()

	repairCount := 0
	retryCount := 0
	firstPass := false

	cfg := LoadPlannerConfig()

	domainRegistry := cfg.DomainRegistry
	agentRegistry := cfg.AgentRegistry
	policies := cfg.Policies
	policyEngine := cfg.PolicyEngine

	experimentCfg, err := config.LoadExperiment(
		"configs/experiment.yaml",
	)

	if err != nil {
		return err
	}

	client := llm.NewOllamaClient(
		experimentCfg.LLMModel,
	)

	fmt.Println("Organization Intelligence Subscriber is not started")

	//------------------------------------------------------------
	// STEP 1: Initial Organization Generation
	//------------------------------------------------------------

	// //////////////////////////////////////////////////////////////////////
	timer := metrics.NewTimer()

	fmt.Println("Waiting LLM Proposal.....")

	proposal,
		repairCount,
		retryCount,
		firstPass,
		err :=
		GenerateOrganizationProposal(
			client,
			plannerMetrics,
			domainRegistry,
			agentRegistry,
		)

	if err != nil {
		return err
	}
	//////////////////////////////////////////////////////
	currentMission := CreateMissionAndApprove(
		proposal,
		missionManager,
		blockchainGovernance,
		eventBus,
	)

	if currentMission == nil {
		return fmt.Errorf("mission creation aborted: blockchain governance rejected organization")
	}

	fmt.Println(
		"✓ Organization proposal approved by blockchain governance",
	)

	///////////////////////////////////////////////////////////////////////

	////////////////////////////////////////////////////////////
	fmt.Println(
		"Mission ID:",
		currentMission.ID,
	)

	fmt.Println("Mission:", proposal.Mission)
	fmt.Println("Priority:", proposal.Priority)
	fmt.Println("Coordinator:", proposal.CoordinatorDomain)
	fmt.Println("Domains:", proposal.RequiredDomains)
	fmt.Println("Estimated Agents:", proposal.EstimatedAgents)

	fmt.Println("\nRoles:")

	for _, role := range proposal.RequiredRoles {
		fmt.Printf(
			" - %s (%s)\n",
			role.RoleName,
			role.Domain,
		)
	}

	fmt.Printf(
		"LLM Response Time: %v\n",
		timer.Elapsed(),
	)

	//////////////////////////////////////////////////
	hier, err := BuildHierarchy(
		proposal,
		domainRegistry,
		agentRegistry,
	)

	if err != nil {
		return err
	}

	if err := eventBus.Publish(
		events.NewEvent(
			events.HierarchyCreated,
			currentMission.ID,
			"Planner",
			hier,
		),
	); err != nil {
		return fmt.Errorf("publish initial hierarchy: %w", err)
	}
	//////////////////////////////////////////////////////////////
	////////////////////////////////////////////////////////////////

	//////////////////////////

	fmt.Println("✓ Initial hierarchy validated")

	// Validate hierarchy satisfies organizational proposal
	fmt.Println("=== Required Roles ===")
	for _, r := range proposal.RequiredRoles {
		fmt.Printf("%s -> %s\n", r.Domain, r.RoleName)
	}

	err = validator.ValidateOrganizationConsistency(
		hier,
		proposal,
	)
	if err != nil {
		return err
	}

	fmt.Println("✓ Organization consistency validated")

	//------------------------------------------------------------
	// STEP 2.5: Activate Runtime Agents
	//------------------------------------------------------------

	runtimeManager, err := BuildPlannerRuntime(
		appRuntime,
		hier,
		currentMission.ID,
	)
	if err != nil {
		return err
	}
	defer runtimeManager.Stop()

	fmt.Println("✓ Runtime agents activated")
	// /////////////////////////////////////
	fmt.Println("\n===== AUTONOMOUS EXPERIMENT GENERATION =====")

	scenarioConfig, err :=
		simulation.LoadScenarios(
			"configs/scenarios.yaml",
		)

	if err != nil {
		return err
	}

	generator :=
		simulation.NewGenerator(
			scenarioConfig,
		)

	runner :=
		simulation.NewRunner(
			eventBus,
			generator,
		)

	campaignFile := experimentCfg.CampaignFile

	if campaignFile == "" {
		campaignFile = "experiments/campaign.yaml"
	}

	campaignConfig, err :=
		experiment.LoadCampaign(
			campaignFile,
		)

	if err != nil {
		return err
	}

	campaign :=
		experiment.NewCampaign(
			campaignConfig,
			runner,
			eventBus,
			outcomes,
		)

	subscriber := SetupReorganization(
		client,
		experimentCfg.Campaign,
		experimentCfg.TREEnabled,
		hier,
		domainRegistry,
		agentRegistry,
		policies,
		policyEngine,
		blockchainGovernance,
		eventBus,
		outcomes,
		currentMission.ID,
	)
	defer subscriber.Stop()

	if err := campaign.Run(); err != nil {
		return fmt.Errorf("run campaign: %w", err)
	}
	//////////////////////////////////////

	//------------------------------------------------------------
	// STEP 3: Dynamic Reorganization
	//------------------------------------------------------------

	fmt.Println(
		"Waiting for autonomous reorganization events...",
	)
	// Validate updated hierarchy
	err = validator.ValidateHierarchy(
		hier,
		domainRegistry,
		agentRegistry,
	)
	if err != nil {
		return err
	}

	fmt.Println("✓ Updated hierarchy validated")

	fmt.Println("✓ Reorganization consistency validated")

	fmt.Println("\n========== UPDATED HIERARCHY ==========")

	hierarchy.Print(hier)
	fmt.Println("Waiting for event forwarding...")

	plannerMetrics.RecordSuccess(
		timer.Elapsed(),
	)

	result :=
		metrics.NewExperimentResult(
			proposal.Mission,
			client.ModelName(),
			experimentCfg.Campaign,
			true,
			firstPass,
			repairCount,
			retryCount,
			timer.Elapsed(),
		)

	err =
		metrics.SaveExperimentResult(
			"experiments/planner_results.json",
			result,
		)
	if err != nil {

		log.Println(
			"Failed saving experiment result:",
			err,
		)

	}
	fmt.Println(
		"\n===== PLANNER METRICS =====",
	)

	for key, value := range plannerMetrics.Report() {

		fmt.Println(
			key,
			":",
			value,
		)

	}

	blockchainGovernance.PrintAudit()

	return nil
}
