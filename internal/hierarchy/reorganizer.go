package hierarchy

import (
	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/policy"
)

func ApplyReorganization(
	h *Hierarchy,
	intent llm.ReorganizationIntent,
	agentRegistry *config.AgentRegistry,
	policies *policy.Policies,
	bus *events.Bus,
	missionID string,
) error {

	bus.Publish(
		events.NewEvent(
			events.ReorganizationStarted,
			missionID,
			"HierarchyEngine",
			intent,
		),
	)

	// Remove deactivated domains
	for _, domain := range intent.DeactivateDomains {

		if policies.Coordinator.CannotBeDeactivated &&
			domain == intent.Coordinator {

			continue
		}

		removeDomain(
			h,
			domain,
			bus,
			missionID,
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

    bus.Publish(
        events.NewEvent(
            events.DomainAlreadyActive,
            missionID,
            "HierarchyEngine",
            events.DomainPayload{
                Domain: domain,
            },
        ),
    )

    continue
}

		node := Node{
    Domain: domain,
    Agents: []AgentNode{},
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

				node.Agents = append(node.Agents, AgentNode{
					Agent: agent,
				})
			}
		}

		h.Nodes = append(
			h.Nodes,
			node,
		)

		bus.Publish(
			events.NewEvent(
				events.DomainActivated,
				missionID,
				"HierarchyEngine",
				events.DomainPayload{
					Domain: domain,
				},
			),
		)

	}

	// Update coordinator if changed
	for i := range h.Nodes {

		if h.Nodes[i].Domain == intent.Coordinator {

			h.Nodes[i].Coordinator = true

		} else {

			h.Nodes[i].Coordinator = false

		}
	}
bus.Publish(
    events.NewEvent(
        events.HierarchyUpdated,
        missionID,
        "HierarchyEngine",
        *h,
    ),
)
	bus.Publish(
		events.NewEvent(
			events.ReorganizationCompleted,
			missionID,
			"HierarchyEngine",
			intent,
		),
	)

	
	return nil
}

func removeDomain(
	h *Hierarchy,
	domain string,
	bus *events.Bus,
	missionID string,
) {

	nodes := make([]Node, 0)

	for _, node := range h.Nodes {

		if node.Domain != domain {
			nodes = append(nodes, node)
		}
	}

	h.Nodes = nodes

	bus.Publish(
		events.NewEvent(
			events.DomainDeactivated,
			missionID,
			"HierarchyEngine",
			events.DomainPayload{
				Domain: domain,
			},
		),
	)

}
