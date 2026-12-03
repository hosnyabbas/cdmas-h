package intelligence

import (
	"time"

	"github.com/google/uuid"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

type OrganizationManager struct {
	AgentRegistry *config.AgentRegistry

	EventBus *events.Bus
}

func NewOrganizationManager(
	agents *config.AgentRegistry,
	bus *events.Bus,
) *OrganizationManager {

	return &OrganizationManager{

		AgentRegistry: agents,

		EventBus: bus,
	}
}

func (m *OrganizationManager) CreateHierarchy(
	proposal llm.OrganizationProposal,
	missionID string,
) hierarchy.Hierarchy {

	h :=
		hierarchy.GenerateHierarchy(
			proposal,
			m.AgentRegistry,
		)

	domains := make([]string, 0)

	for _, node := range h.Nodes {

		domains = append(
			domains,
			node.Domain,
		)
	}

	m.EventBus.Publish(events.Event{

		ID: uuid.New().String(),

		Time: time.Now(),

		Type: events.HierarchyCreated,

		Source: "OrganizationManager",

		MissionID: missionID,

		Payload: events.HierarchyPayload{

			Mission: proposal.Mission,

			Domains: domains,
		},
	})

	return h
}
