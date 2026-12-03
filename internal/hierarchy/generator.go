package hierarchy

import (
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func GenerateHierarchy(
	proposal llm.OrganizationProposal,
	agentRegistry *config.AgentRegistry,
) Hierarchy {

	h := Hierarchy{
		Mission: proposal.Mission,
	}

	for _, domain := range proposal.RequiredDomains {

		node := Node{
			Domain: domain,
		}

		// Get agents belonging to this domain
		agents := agentRegistry.FindByDomain(domain)

		for _, agent := range agents {
			node.Agents = append(node.Agents, AgentNode{
				Agent: agent,
			})
		}

		// Mark coordinator domain
		if domain == proposal.CoordinatorDomain {
			node.Coordinator = true
		}

		h.Nodes = append(
			h.Nodes,
			node,
		)
	}

	return h
}
