package hierarchy

import (
	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/policy"
)

func ApplyReorganization(
	h *Hierarchy,
	intent llm.ReorganizationIntent,
	agentRegistry *config.AgentRegistry,
	policies *policy.Policies,
) {

	// Remove deactivated domains
	for _, domain := range intent.DeactivateDomains {

		if policies.Coordinator.CannotBeDeactivated &&
			domain == intent.Coordinator {

			continue
		}

		removeDomain(
			h,
			domain,
		)
	}

	// Add activated domains
	for _, domain := range intent.ActivateDomains {

		// Avoid duplicate domains
		exists := false

		for _, node := range h.Nodes {
			if node.Domain == domain {
				exists = true
				break
			}
		}

		if exists {
			continue
		}

		node := Node{
			Domain: domain,
		}

		// Add agents based on requested roles
		for _, role := range intent.RequiredRoles {

			if role.Domain != domain {
				continue
			}

			agents := agentRegistry.FindByRole(
				role.RoleName,
			)

			for _, agent := range agents {

				node.Agents = append(
					node.Agents,
					agent,
				)
			}
		}

		h.Nodes = append(
			h.Nodes,
			node,
		)
	}

	// Update coordinator if changed
	for i := range h.Nodes {

		if h.Nodes[i].Domain == intent.Coordinator {
			h.Nodes[i].Coordinator = true
		}
	}
}

func removeDomain(
	h *Hierarchy,
	domain string,
) {

	nodes := make([]Node, 0)

	for _, node := range h.Nodes {

		if node.Domain != domain {
			nodes = append(nodes, node)
		}
	}

	h.Nodes = nodes
}
