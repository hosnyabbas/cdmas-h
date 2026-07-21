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

	// Load available domains
	cfg, err := config.LoadDomains("configs/domains.yaml")
	if err != nil {
		log.Fatal(err)
	}

	// Create registry
	registry := config.NewDomainRegistry(cfg)
	fmt.Println("Available domains:", registry.IDs())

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
	err = validator.ValidateProposal(proposal, registry)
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

	hier := hierarchy.GenerateHierarchy(proposal)
	hierarchy.Print(hier)
}
