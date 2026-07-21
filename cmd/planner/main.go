package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
	"github.com/hosny/CDHMAS/internal/validator"
)

func main() {

	// Load domains
	domainCfg, err := config.LoadDomains("configs/domains.yaml")
	if err != nil {
		log.Fatal(err)
	}

	domainRegistry := config.NewDomainRegistry(domainCfg)

	fmt.Println("Available domains:", domainRegistry.IDs())

	// Load agents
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

	//fmt.Println("Loaded agents:", len(agentRegistry.All()))

	//fmt.Println("Loaded agents:", len(agentCfg.Agents))
	agents := agentRegistry.FindByDomain("EvacuationManagement")
	fmt.Println("\nEvacuation agents:")
	for _, a := range agents {
		fmt.Println(
			" -",
			a.ID,
			a.Name,
			a.Role,
		)
	}
	/////////////////////////////
	client := llm.NewOllamaClient()
	timer := metrics.NewTimer()
	answer, err := client.Generate(llm.MissionPrompt)
	if err != nil {
		log.Fatal(err)
	}

	var proposal llm.OrganizationProposal

	err = json.Unmarshal([]byte(answer), &proposal)
	if err != nil {
		log.Fatal(err)
	}
	err = validator.ValidateProposal(proposal, domainRegistry)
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
		fmt.Printf(" - %s (%s)\n", role.RoleName, role.Domain)
	}
	fmt.Printf("LLM Response Time: %v\n", timer.Elapsed())

	hier := hierarchy.GenerateHierarchy(
		proposal,
		agentRegistry,
	)

	hierarchy.Print(hier)
}
