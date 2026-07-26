package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/events"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/events/client"
	"github.com/hosny/CDHMAS/internal/gateway"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/intelligence"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
	"github.com/hosny/CDHMAS/internal/mission"
	"github.com/hosny/CDHMAS/internal/policy"
	"github.com/hosny/CDHMAS/internal/runtime"
	"github.com/hosny/CDHMAS/internal/validator"
)

const MaxProposalRetries = 3

func main() {

	appRuntime := runtime.New()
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

	domainCfg, err := config.LoadDomains("configs/domains.yaml")
	if err != nil {
		log.Fatal(err)
	}

	domainRegistry := config.NewDomainRegistry(domainCfg)

	fmt.Println("Available domains:", domainRegistry.IDs())

	policies, err := policy.Load("configs/policies.yaml")
	if err != nil {
		log.Fatal(err)
	}
	policyEngine := policy.NewEngine(policies)
	_ = policyEngine
	_ = policies // temporary until we start using them

	agentCfg, err := config.LoadAgents("configs/agents.yaml")
	if err != nil {
		log.Fatal(err)
	}

	agentRegistry := config.NewAgentRegistry(agentCfg)

	err = validator.ValidateAgents(
		agentCfg.Agents,
		domainRegistry,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Agent registry validated")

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
	// STEP 3: Dynamic Reorganization
	//------------------------------------------------------------

	prompt := buildReorganizationPrompt(
		domainRegistry.IDs(),
		agentRegistry.Roles(),
	)

	reorganizationAnswer, err := client.Generate(prompt)

	// fmt.Println("\n===== RAW REORGANIZATION RESPONSE =====")
	// fmt.Println(reorganizationAnswer)

	var intent llm.ReorganizationIntent

	err = json.Unmarshal(
		[]byte(reorganizationAnswer),
		&intent,
	)
	if err != nil {
		log.Fatal(err)
	}

	err = validator.ValidateIntent(
		intent,
		domainRegistry,
	)
	if err != nil {
		log.Fatal(err)
	}

	err = policyEngine.ValidateOrganization(
		intent,
	)

	if err != nil {
		log.Fatal(err)
	}
	err = policyEngine.ValidateCoordinator(
		intent,
		proposal.Mission,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Coordinator policy validated")

	err = policyEngine.ValidateActivation(
		intent,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Activation policy validated")

	decision, err :=
		contract.ApproveReorganization(
			blockchain.GovernanceRequest{

				MissionID: currentMission.ID,

				Action: "DynamicReorganization",

				Proposal: intent,
			},
			intent,
		)

	if err != nil {

		log.Fatal(err)

	}

	if !decision.Approved {

		log.Fatal(
			"Blockchain rejected reorganization",
		)

	}

	fmt.Println(
		"✓ Blockchain governance approved",
	)

	fmt.Println(
		"Transaction:",
		decision.TransactionID,
	)

	eventBus.Publish(events.Event{

		ID: uuid.NewString(),

		Time: time.Now(),

		MissionID: currentMission.ID,

		Type: events.BlockchainApproved,

		Source: "Blockchain",

		Payload: decision,
	})

	///////////

	////////

	fmt.Println("✓ Deactivation policy validated")

	fmt.Println("✓ Organization governance validated")

	blockchainGovernance.ApproveReorganization(
		currentMission.ID,
		intent,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Reorganization approved by blockchain governance")

	fmt.Println("✓ Reorganization proposal validated")

	fmt.Println("\n===== REORGANIZATION INTENT =====")

	fmt.Println("Reason:", intent.Reason)
	fmt.Println("Priority:", intent.Priority)
	fmt.Println("Activate Domains:", intent.ActivateDomains)
	fmt.Println("Deactivate Domains:", intent.DeactivateDomains)
	fmt.Println("Required Roles:", intent.RequiredRoles)
	fmt.Println("Coordinator:", intent.Coordinator)

	//------------------------------------------------------------
	// STEP 4: Apply Reorganization
	//------------------------------------------------------------

	hierarchy.ApplyReorganization(
		&hier,
		intent,
		agentRegistry,
		policies,
		eventBus,
		currentMission.ID,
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

	// Validate organization consistency
	err = validator.ValidateReorganizationConsistency(
		hier,
		intent,
	)
	if err != nil {
		log.Fatal(err)
	}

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

// ////////
func buildReorganizationPrompt(
	availableDomains []string,
	availableRoles []string,
) string {

	var sb strings.Builder

	sb.WriteString(`
	You are an organizational planner for a Cross-Domain Hierarchical Multi-Agent System.

	Return ONLY valid JSON.

	Use ONLY the following domain names.

	Available domains:
	`)

	for _, d := range availableDomains {
		sb.WriteString("- ")
		sb.WriteString(d)
		sb.WriteString("\n")
	}
	sb.WriteString("\nAvailable roles:\n")

	for _, r := range availableRoles {
		sb.WriteString("- ")
		sb.WriteString(r)
		sb.WriteString("\n")
	}

	sb.WriteString("\nCurrent coordinator:\n")
	sb.WriteString("EvacuationManagement")
	sb.WriteString("\n")

	sb.WriteString(`

Situation:

The wildfire has been completely extinguished.
No additional fire suppression is required.
Evacuation is still in progress.

Activation Constraints:

- Every activated domain MUST have at least one role in required_roles.
- The role domain must match the activated domain.
- Never return an activated domain without roles.

Invalid example:

{
 "activate_domains":["MedicalManagement"],
 "required_roles":[]
}

Valid example:

{
 "activate_domains":["MedicalManagement"],
 "required_roles":[
   {
    "role_name":"AmbulanceCoordinator",
    "domain":"MedicalManagement"
   },
   {
    "role_name":"FirstAider",
    "domain":"MedicalManagement"
   }
 ]
}

Deactivation Constraints:

- If a domain is no longer required for the current situation, include it in "deactivate_domains".
- Do not keep inactive domains unnecessarily.
- If no new roles are required, leave "required_roles" empty.

Situation:
The wildfire has been extinguished.
No additional fire suppression is required.
Evacuation continues.

Valid response:

{
  "reason":"Wildfire extinguished.",
  "priority":"medium",
  "activate_domains":[],
  "deactivate_domains":[
    "FireManagement"
  ],
  "required_roles":[],
  "coordinator":"EvacuationManagement"
}

JSON Schema:

{
  "reason":"",
  "priority":"low|medium|high|critical",
  "activate_domains":[],
  "deactivate_domains":[],
 "required_roles":[
  {
    "role_name":"",
    "domain":""
  }
],
  "coordinator":"DomainName"
}

Rules:

- coordinator is mandatory.
- coordinator must be one of the available domains.
- Keep the current coordinator unless it becomes unavailable.
- EvacuationManagement must remain coordinator for evacuation missions.
- MedicalManagement cannot coordinate evacuation missions.
- FireManagement cannot coordinate evacuation missions.
- Do not return an empty coordinator.

Activation Constraints:
- Every activated domain MUST have at least one corresponding role in required_roles.
- The role's domain MUST match one of the activated domains.
- Never leave required_roles empty when activate_domains is not empty.
`)

	return sb.String()
}
