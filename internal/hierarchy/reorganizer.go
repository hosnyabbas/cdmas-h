package hierarchy

import (
	"time"

	"github.com/google/uuid"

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
	bus.Publish(events.Event{
		ID:        uuid.New().String(),
		Time:      time.Now(),
		Type:      events.ReorganizationStarted,
		Source:    "HierarchyEngine",
		MissionID: missionID,
		Payload:   intent,
	})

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

				node.Agents = append(node.Agents, AgentNode{
					Agent: agent,
				})
			}
		}

		h.Nodes = append(
			h.Nodes,
			node,
		)

		bus.Publish(events.Event{

			ID: uuid.New().String(),

			Time: time.Now(),

			Type: events.DomainActivated,

			Source: "HierarchyEngine",

			MissionID: missionID,

			Payload: events.DomainPayload{
				Domain: domain,
			},
		})

	}

	// Update coordinator if changed
	for i := range h.Nodes {

		if h.Nodes[i].Domain == intent.Coordinator {

			h.Nodes[i].Coordinator = true

		} else {

			h.Nodes[i].Coordinator = false

		}
	}

	bus.Publish(events.Event{
		ID:        uuid.New().String(),
		Time:      time.Now(),
		Type:      events.ReorganizationCompleted,
		Source:    "HierarchyEngine",
		MissionID: missionID,
		Payload:   intent,
	})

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

	bus.Publish(events.Event{

		ID: uuid.New().String(),

		Time: time.Now(),

		Type: events.DomainDeactivated,

		Source:    "HierarchyEngine",
		MissionID: missionID,
		Payload: events.DomainPayload{
			Domain: domain,
		},
	})

}
