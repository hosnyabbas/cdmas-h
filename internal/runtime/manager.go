package runtime

import (
	"fmt"
	"github.com/google/uuid"
	"time"
    agentpkg "github.com/hosny/CDHMAS/internal/agent"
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

			runtimeAgent := &Agent{

        BaseAgent: agentpkg.NewBaseAgent(
                cfg.ID,
                cfg.Name,
                cfg.Role,
                node.Domain,
        ),

        Mailbox: NewMailbox(),

        Knowledge: make(map[string]any),
}

            runtimeAgent.Start()

m.directory.Register(runtimeAgent)

			if m.EventBus != nil {

				m.EventBus.Publish(events.Event{

					ID: uuid.NewString(),

					Time: time.Now(),

					Type: events.AgentCreated,

					Source: "RuntimeManager",

					Payload: events.AgentCreatedPayload{

						AgentID: runtimeAgent.ID(),
Name:    runtimeAgent.Name(),
Domain:  runtimeAgent.Domain(),
Role:    runtimeAgent.Role(),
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
