package hierarchy

import (
	"fmt"
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/policy"
)

// ReorganizationError identifies whether a failed operation committed
// its hierarchy changes.
type ReorganizationError struct {
	Committed bool
	Err       error
}

func (e *ReorganizationError) Error() string {
	return e.Err.Error()
}

func (e *ReorganizationError) Unwrap() error {
	return e.Err
}

func reorganizationError(committed bool, err error) error {
	return &ReorganizationError{
		Committed: committed,
		Err:       err,
	}
}

func ApplyReorganization(
	h *Hierarchy,
	intent llm.ReorganizationIntent,
	agentRegistry *config.AgentRegistry,
	policies *policy.Policies,
	bus *events.Bus,
	missionID string,
) error {

	if err := bus.Publish(
		events.NewEvent(
			events.ReorganizationStarted,
			missionID,
			"HierarchyEngine",
			intent,
		),
	); err != nil {
		return fmt.Errorf("publish reorganization started: %w", err)
	}

	staged := *h
	staged.Nodes = append([]Node(nil), h.Nodes...)

	// Remove deactivated domains.
	for _, domain := range intent.DeactivateDomains {

		if policies.Coordinator.CannotBeDeactivated &&
			domain == intent.Coordinator {
			continue
		}

		if err := removeDomain(&staged, domain, bus, missionID); err != nil {
			return err
		}
	}

	// Add activated domains.
	for _, domain := range intent.ActivateDomains {

		// Avoid duplicate domains.
		exists := false

		for _, node := range staged.Nodes {
			if node.Domain == domain {
				exists = true
				break
			}
		}

		if exists {
			if err := bus.Publish(
				events.NewEvent(
					events.DomainAlreadyActive,
					missionID,
					"HierarchyEngine",
					events.DomainPayload{
						Domain: domain,
					},
				),
			); err != nil {
				return fmt.Errorf("publish domain already active (%s): %w", domain, err)
			}

			continue
		}

		node := Node{
			Domain: domain,
			Agents: []AgentNode{},
		}

		// Add agents based on requested roles.
		for _, role := range intent.RequiredRoles {

			if role.Domain != domain {
				continue
			}

			agents := agentRegistry.FindByRole(role.RoleName)

			for _, agent := range agents {
				node.Agents = append(node.Agents, AgentNode{
					Agent: agent,
				})
			}
		}

		staged.Nodes = append(staged.Nodes, node)

		if err := bus.Publish(
			events.NewEvent(
				events.DomainActivated,
				missionID,
				"HierarchyEngine",
				events.DomainPayload{
					Domain: domain,
				},
			),
		); err != nil {
			return fmt.Errorf("publish domain activated (%s): %w", domain, err)
		}
	}

	// Update coordinator if changed.
	for i := range staged.Nodes {
		if staged.Nodes[i].Domain == intent.Coordinator {
			staged.Nodes[i].Coordinator = true
		} else {
			staged.Nodes[i].Coordinator = false
		}
	}

	if err := bus.Publish(
		events.NewEvent(
			events.HierarchyUpdated,
			missionID,
			"HierarchyEngine",
			staged,
		),
	); err != nil {
		return reorganizationError(
			false,
			fmt.Errorf("publish hierarchy updated: %w", err),
		)
	}

	*h = staged

	if err := bus.Publish(
		events.NewEvent(
			events.ReorganizationCompleted,
			missionID,
			"HierarchyEngine",
			intent,
		),
	); err != nil {
		return reorganizationError(
			true,
			fmt.Errorf("publish reorganization completed: %w", err),
		)
	}

	return nil
}

func removeDomain(
	h *Hierarchy,
	domain string,
	bus *events.Bus,
	missionID string,
) error {

	nodes := make([]Node, 0)

	for _, node := range h.Nodes {
		if node.Domain != domain {
			nodes = append(nodes, node)
		}
	}

	h.Nodes = nodes

	if err := bus.Publish(
		events.NewEvent(
			events.DomainDeactivated,
			missionID,
			"HierarchyEngine",
			events.DomainPayload{
				Domain: domain,
			},
		),
	); err != nil {
		return fmt.Errorf("publish domain deactivated (%s): %w", domain, err)
	}

	return nil
}
