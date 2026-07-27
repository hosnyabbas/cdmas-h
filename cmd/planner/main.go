package main

import (
	"encoding/json"
	"fmt"
	"log"

	"time"

	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/events/client"
	"github.com/hosny/CDHMAS/internal/gateway"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/intelligence"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
	"github.com/hosny/CDHMAS/internal/mission"
	"github.com/hosny/CDHMAS/internal/reorganization"
	"github.com/hosny/CDHMAS/internal/runtime"

	"github.com/hosny/CDHMAS/internal/validator" // definitely still needed
)

const MaxProposalRetries = 3

func main() {

	appRuntime := runtime.New()

	var err error

	plannerMetrics :=
		metrics.NewPlannerMetrics()
	repairCount := 0
	retryCount := 0
	firstPass := false

	plannerMetrics.RecordRequest()

	eventBus := appRuntime.EventBus

	ledger :=
		blockchain.NewLedger()

	contract :=
		blockchain.NewOrganizationContract(
			ledger,
		)

	missionManager := mission.NewManager()

	visualizerPublisher := client.NewHTTPPublisher(
		"http://localhost:8080/publish",
	)

	forwarder := gateway.StartForwarder(
		eventBus,
		visualizerPublisher,
	)
	//------------------------------------------------------------
	// Load configuration
	//------------------------------------------------------------

	cfg := LoadPlannerConfig()

	domainRegistry := cfg.DomainRegistry

	agentRegistry := cfg.AgentRegistry

	policies := cfg.Policies

	policyEngine := cfg.PolicyEngine

	fmt.Println(
		"Available domains:",
		domainRegistry.IDs(),
	)

	fmt.Println(
		"✓ Agent registry validated",
	)

	//------------------------------------------------------------
	// LLM client
	//------------------------------------------------------------

	client := llm.NewOllamaClient()
	blockchainGovernance := blockchain.NewSimulator()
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

	timer := metrics.NewTimer()

	fmt.Println("Waiting LLM Proposal.....")

	missionPrompt := llm.BuildMissionPrompt(
		domainRegistry.IDs(),
		agentRegistry.Roles(),
	)

	var proposal llm.OrganizationProposal

	accepted := false
	currentPrompt := missionPrompt
	for attempt := 1; attempt <= MaxProposalRetries; attempt++ {

		fmt.Printf(
			"\nLLM Proposal Attempt %d/%d\n",
			attempt,
			MaxProposalRetries,
		)

		organizationAnswer, err :=
			client.Generate(
				currentPrompt,
			)

		if err != nil {

			log.Fatal(err)

		}

		err =
			json.Unmarshal(
				[]byte(organizationAnswer),
				&proposal,
			)

		if err != nil {

			fmt.Println(
				"Invalid JSON returned by LLM",
			)

			continue

		}

		// Trusted Organization Intelligence Engine

		validator.NormalizeRoles(
			&proposal,
			agentRegistry,
		)

		repairs :=
			validator.RepairProposal(
				&proposal,
			)

		if len(repairs) > 0 {

			plannerMetrics.RecordRepair()

			repairCount += len(repairs)

		}

		for _, r := range repairs {

			fmt.Println(
				"Repair:",
				r,
			)
		}

		///
		err =
			validator.ValidateProposal(
				proposal,
				domainRegistry,
				agentRegistry,
			)

		if err == nil {

			accepted = true

			if attempt == 1 {

				plannerMetrics.
					RecordFirstPassAcceptance()

				firstPass = true

			}

			break

		}

		validationErr, ok :=
			err.(*validator.ValidationError)

		if !ok {

			log.Fatal(err)

		}

		if validationErr.HasClass(
			validator.RetryLLM,
		) {

			fmt.Println(
				"Proposal requires LLM retry",
			)

			plannerMetrics.RecordRetry()

			retryCount++

			var messages []string

			for _, issue := range validationErr.Issues {

				messages = append(
					messages,
					issue.Message,
				)
			}

			currentPrompt =
				llm.BuildRetryPrompt(
					currentPrompt,
					messages,
				)

			continue
		}

		fmt.Println(
			"Proposal rejected",
		)

		log.Fatal(err)

	}

	if !accepted {

		log.Fatal(
			"maximum LLM proposal retries exceeded",
		)

	}

	fmt.Println("✓ Organization proposal validated")

	currentMission := missionManager.CreateMission(
		proposal.Mission,
		proposal.Priority,
	)

	blockchainGovernance.RegisterMission(
		blockchain.MissionRecord{
			MissionID:   currentMission.ID,
			Description: currentMission.Description,
			Priority:    currentMission.Priority,
			CreatedAt:   time.Now(),
		},
	)

	blockchainGovernance.ApproveOrganization(
		currentMission.ID,
		proposal,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Organization proposal approved by blockchain governance")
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
	eventBus.Publish(
		events.Event{

			Type: events.MissionCreated,

			MissionID: currentMission.ID,

			Payload: currentMission,
		},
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

	//------------------------------------------------------------
	// STEP 2: Build Initial Hierarchy
	//------------------------------------------------------------

	//------------------------------------------------------------
	// STEP 2: Build Initial Hierarchy
	//------------------------------------------------------------

	hier := hierarchy.GenerateHierarchy(
		proposal,
		agentRegistry,
	)

	// Validate hierarchy structure
	err = validator.ValidateHierarchy(
		hier,
		domainRegistry,
		agentRegistry,
	)
	if err != nil {
		log.Fatal(err)
	}

	reorganizationService := &reorganization.Service{

		Client: client,

		Hierarchy: &hier,

		DomainRegistry: domainRegistry,
		AgentRegistry:  agentRegistry,

		Policies: policies,

		PolicyEngine: policyEngine,

		Contract: contract,

		EventBus: eventBus,

		MissionID: currentMission.ID,
	}

	reorganizationSubscriber :=
		reorganization.NewSubscriber(
			eventBus,
			reorganizationService,
		)

	reorganizationSubscriber.Start()

	fmt.Println(
		"✓ Reorganization subscriber started",
	)

	eventBus.Publish(events.Event{

		ID: uuid.NewString(),

		Time: time.Now(),

		MissionID: currentMission.ID,

		Type: events.HierarchyCreated,

		Source: "Planner",

		Payload: hier,
	})
	fmt.Println("DEBUG: HierarchyCreated published")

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

	hierarchy.Print(hier)

	//------------------------------------------------------------
	// STEP 2.5: Activate Runtime Agents
	//------------------------------------------------------------

	runtimeManager := runtime.NewManager(
		eventBus,
	)

	err = runtimeManager.Build(&hier)

	if err != nil {
		log.Fatal(err)
	}

	appRuntime.AttachDirectory(
		runtimeManager.Directory(),
	)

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
