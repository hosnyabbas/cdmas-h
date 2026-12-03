package validator

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
)

func ValidateHierarchy(
	h hierarchy.Hierarchy,
	domainRegistry *config.DomainRegistry,
	agentRegistry *config.AgentRegistry,
) error {

	errs := &ValidationError{}

	// implementation will be added step by step
	coordinators := 0

	for _, node := range h.Nodes {

		if node.Coordinator {
			coordinators++
		}
	}

	if coordinators != 1 {

		errs.Add(
			fmt.Sprintf(
				"hierarchy has %d coordinators (expected 1)",
				coordinators,
			),
		)
	}

	for _, node := range h.Nodes {

		if !domainRegistry.Exists(node.Domain) {

			errs.Add(
				fmt.Sprintf(
					"unknown domain: %s",
					node.Domain,
				),
			)
		}
	}

	seenDomains := make(map[string]bool)

	for _, node := range h.Nodes {

		if seenDomains[node.Domain] {

			errs.Add(
				fmt.Sprintf(
					"duplicate domain: %s",
					node.Domain,
				),
			)
		}

		seenDomains[node.Domain] = true
	}

	for _, node := range h.Nodes {

		for _, agent := range node.Agents {

			if agent.Domain != node.Domain {

				errs.Add(fmt.Sprintf(
					"agent %s belongs to %s but is placed in %s",
					agent.ID,
					agent.Domain,
					node.Domain,
				))
			}
		}
	}

	for _, node := range h.Nodes {

		for _, agent := range node.Agents {

			if !agentRegistry.Exists(agent.ID) {

				errs.Add(fmt.Sprintf(
					"unknown agent: %s",
					agent.ID,
				))
			}
		}
	}
	seenAgents := make(map[string]bool)

	for _, node := range h.Nodes {

		for _, agent := range node.Agents {

			if seenAgents[agent.ID] {

				errs.Add(fmt.Sprintf(
					"duplicate agent: %s",
					agent.ID,
				))
			}

			seenAgents[agent.ID] = true
		}
	}

	for _, node := range h.Nodes {

		if node.Coordinator && len(node.Agents) == 0 {

			errs.Add(fmt.Sprintf(
				"coordinator domain %s has no agents",
				node.Domain,
			))
		}
	}
	////////////
	if errs.HasErrors() {
		return errs
	}

	return nil
}
