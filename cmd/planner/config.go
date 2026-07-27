package main

import (
	"log"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/policy"
	"github.com/hosny/CDHMAS/internal/validator"
)

type PlannerConfig struct {
	DomainRegistry *config.DomainRegistry
	AgentRegistry  *config.AgentRegistry
	Policies       *policy.Policies
	PolicyEngine   *policy.Engine
}

func LoadPlannerConfig() *PlannerConfig {

	//------------------------------------------------------------
	// Load domains
	//------------------------------------------------------------

	domainCfg, err := config.LoadDomains(
		"configs/domains.yaml",
	)
	if err != nil {
		log.Fatal(err)
	}

	domainRegistry :=
		config.NewDomainRegistry(domainCfg)

	//------------------------------------------------------------
	// Load policies
	//------------------------------------------------------------

	policies, err := policy.Load(
		"configs/policies.yaml",
	)
	if err != nil {
		log.Fatal(err)
	}

	policyEngine :=
		policy.NewEngine(policies)

	//------------------------------------------------------------
	// Load agents
	//------------------------------------------------------------

	agentCfg, err := config.LoadAgents(
		"configs/agents.yaml",
	)
	if err != nil {
		log.Fatal(err)
	}

	agentRegistry :=
		config.NewAgentRegistry(agentCfg)

	//------------------------------------------------------------
	// Validate configuration
	//------------------------------------------------------------

	err = validator.ValidateAgents(
		agentCfg.Agents,
		domainRegistry,
	)

	if err != nil {
		log.Fatal(err)
	}

	return &PlannerConfig{

		DomainRegistry: domainRegistry,

		AgentRegistry: agentRegistry,

		Policies: policies,

		PolicyEngine: policyEngine,
	}
}
