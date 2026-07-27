package runtime

import (
	"fmt"
	"github.com/google/uuid"
	"time"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/hierarchy"
)

type Manager struct {
	Hierarchy *hierarchy.Hierarchy
	directory *Directory
	EventBus  *events.Bus
}

func NewManager(
	bus *events.Bus,
) *Manager {

	return &Manager{
		directory: NewDirectory(),
		EventBus:  bus,
	}
}

func (m *Manager) Build(
	h *hierarchy.Hierarchy,
) error {

	for _, node := range h.Nodes {

		fmt.Printf(
			"Activated domain: %s\n",
			node.Domain,
		)

		for _, cfg := range node.Agents {

			agent := &Agent{

				ID: cfg.ID,

				Name: cfg.Name,

				Domain: node.Domain,

				Role: cfg.Role,

				Status: AgentIdle,

				Mailbox: NewMailbox(),

				Knowledge: make(map[string]any),
			}

			m.directory.Register(agent)

			if m.EventBus != nil {

				m.EventBus.Publish(events.Event{

					ID: uuid.NewString(),

					Time: time.Now(),

					Type: events.AgentCreated,

					Source: "RuntimeManager",

					Payload: events.AgentCreatedPayload{

						AgentID: agent.ID,

						Name: agent.Name,

						Domain: agent.Domain,

						Role: agent.Role,
					},
				})
			}

		}
	}

	return nil
}

func (m *Manager) Directory() *Directory {
	return m.directory
}
