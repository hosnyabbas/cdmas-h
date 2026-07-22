package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
	"github.com/hosny/CDHMAS/internal/validator"
)

func main() {

	//------------------------------------------------------------
	// Load configuration
	//------------------------------------------------------------

	domainCfg, err := config.LoadDomains("configs/domains.yaml")
	if err != nil {
		log.Fatal(err)
	}

	domainRegistry := config.NewDomainRegistry(domainCfg)

	fmt.Println("Available domains:", domainRegistry.IDs())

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

	//------------------------------------------------------------
	// STEP 1: Initial Organization Generation
	//------------------------------------------------------------

	timer := metrics.NewTimer()

	organizationAnswer, err := client.Generate(llm.MissionPrompt)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n===== RAW ORGANIZATION RESPONSE =====")
	fmt.Println(organizationAnswer)

	var proposal llm.OrganizationProposal

	err = json.Unmarshal(
		[]byte(organizationAnswer),
		&proposal,
	)
	if err != nil {
		log.Fatal(err)
	}

	err = validator.ValidateProposal(
		proposal,
		domainRegistry,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Organization proposal validated")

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

	hier := hierarchy.GenerateHierarchy(
		proposal,
		agentRegistry,
	)

	hierarchy.Print(hier)

	//------------------------------------------------------------
	// STEP 3: Dynamic Reorganization
	//------------------------------------------------------------

	prompt := buildReorganizationPrompt(
		domainRegistry.IDs(),
		agentRegistry.Roles(),
	)

	fmt.Println("\n===== GENERATED PROMPT =====")
	fmt.Println(prompt)

	reorganizationAnswer, err := client.Generate(prompt)

	fmt.Println("\n===== RAW REORGANIZATION RESPONSE =====")
	fmt.Println(reorganizationAnswer)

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

	err = validator.ValidateOrganizationPolicy(
		intent,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Reorganization proposal validated")
	fmt.Println("✓ Organizational policies validated")

	fmt.Println("\n===== REORGANIZATION INTENT =====")

	fmt.Println("Reason:", intent.Reason)

	fmt.Println("Priority:", intent.Priority)

	fmt.Println("Activate Domains:", intent.ActivateDomains)

	fmt.Println("Deactivate Domains:", intent.DeactivateDomains)

	fmt.Println("Required Roles:", intent.RequiredRoles)

	fmt.Println("Coordinator:", intent.Coordinator)

	//------------------------------------------------------------
	// STEP 4 (Next)
	//------------------------------------------------------------
	// hierarchy.ApplyReorganization(hier, reorg, agentRegistry)
}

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

Fire intensity increased.
Several civilians are injured.
Medical support is required.

When activating a new domain, specify the required operational roles needed from that domain.
Do not leave required_roles empty when additional capabilities are required.

JSON Schema:

{
  "reason":"",
  "priority":"low|medium|high|critical",
  "activate_domains":[],
  "deactivate_domains":[],
  "required_roles":[],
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
`)

	return sb.String()
}
