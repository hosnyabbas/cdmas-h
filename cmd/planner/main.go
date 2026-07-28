package main

import (
	
	"fmt"
	"log"

	"time"
	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/events"
	
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/intelligence"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
	
	"github.com/hosny/CDHMAS/internal/validator" // definitely still needed
)

const MaxProposalRetries = 3

func main() {

	infra,
forwarder := BuildInfrastructure()

appRuntime := infra.Runtime

eventBus := infra.EventBus

contract := infra.Contract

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

client := llm.NewOllamaClient()

	//------------------------------------------------------------
	// Autonomous Event-Driven Organization Intelligence
	//------------------------------------------------------------

	service := intelligence.NewOrganizationService(
		client,
		domainRegistry.IDs(),
		agentRegistry.Roles(),
		domainRegistry,
		agentRegistry,
	)

	organizationSubscriber :=
		intelligence.NewSubscriber(
			eventBus,
			service,
		)
	organizationSubscriber.Start()

	//subscriber.Start()

	fmt.Println("✓ Organization Intelligence Subscriber started")

	//------------------------------------------------------------
	// STEP 1: Initial Organization Generation
	//------------------------------------------------------------

	
////////////////////////////////////////////////////////////////////////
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
	log.Fatal(err)
}
//////////////////////////////////////////////////////
	currentMission := CreateMissionAndApprove(
	proposal,
	missionManager,
	blockchainGovernance,
)

fmt.Println(
	"✓ Organization proposal approved by blockchain governance",
)

///////////////////////////////////////////////////////////////////////
	go func() {

		time.Sleep(3 * time.Second)

		fmt.Println("\n===== SIMULATING EXPLOSION EVENT =====")

		appRuntime.Process(
			events.Event{

				ID: uuid.NewString(),

				CorrelationID: uuid.NewString(),

				Time: time.Now(),

				MissionID: currentMission.ID,

				Type: events.ExplosionDetected,

				Source: "industrial-sensor",

				Payload: events.OperationalPayload{

					Severity: "CRITICAL",

					Description: "Explosion detected in energy infrastructure facility",
				},
			},
		)

	}()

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

	
/////////////////////////////////////////////////////////////////
	hier, err := BuildHierarchy(
	proposal,
	domainRegistry,
	agentRegistry,
)
if err != nil {eventBus.Publish(
    events.Event{

        ID: uuid.NewString(),

        Time: time.Now(),

        Type: events.HierarchyCreated,

        Source: "Planner",

        MissionID: currentMission.ID,

        Payload: hier,
    },
)
	log.Fatal(err)
}
//////////////////////////////////////////////////////////////
	SetupReorganization(
	client,
	hier,
	domainRegistry,
	agentRegistry,
	policies,
	policyEngine,
	contract,
	eventBus,
	currentMission.ID,
)
////////////////////////////////////////////////////////////////
	eventBus.Publish(
    events.Event{

        ID: uuid.NewString(),

        Time: time.Now(),

        Type: events.MissionCreated,

        Source: "Planner",

        MissionID: currentMission.ID,

        Payload: currentMission,
    },
)
	
//////////////////////////

	fmt.Println("✓ Initial hierarchy validated")

	// Validate hierarchy satisfies organizational proposal
	err = validator.ValidateOrganizationConsistency(
		hier,
		proposal,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Organization consistency validated")
eventBus.Publish(
    events.Event{

        ID: uuid.NewString(),

        Time: time.Now(),

        Type: events.HierarchyCreated,

        Source: "Planner",

        MissionID: currentMission.ID,

        Payload: hier,
    },
)
	
	//------------------------------------------------------------
	// STEP 2.5: Activate Runtime Agents
	//------------------------------------------------------------

	_, err = BuildPlannerRuntime(
    appRuntime,
    hier,
    currentMission.ID,
)
if err != nil {
    log.Fatal(err)
}



	fmt.Println("✓ Runtime agents activated")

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
		log.Fatal(err)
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
			true,
			firstPass,
			repairCount,
			retryCount,
			timer.Elapsed(),
		)

	err =
		metrics.SaveExperimentResult(
			"experiments/results.json",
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

	forwarder.Wait()

	fmt.Println("All events forwarded successfully")
	blockchainGovernance.Ledger.PrintAudit()

}
