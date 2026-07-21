package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
)

func main() {

	client := llm.NewOllamaClient()
	timer := metrics.NewTimer()
	answer, err := client.Generate(llm.MissionPrompt)
	if err != nil {
		log.Fatal(err)
	}

	var proposal llm.OrganizationProposal
	fmt.Println("========== RAW LLM RESPONSE ==========")
	fmt.Println(answer)
	fmt.Println("======================================")
	err = json.Unmarshal([]byte(answer), &proposal)
	if err != nil {
		log.Fatal(err)
	}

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
}
