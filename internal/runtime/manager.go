package runtime

import (
	"fmt"
	"github.com/google/uuid"
	agentpkg "github.com/hosny/CDHMAS/internal/agent"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/execution"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"time"
)

type Manager struct {

    Hierarchy *hierarchy.Hierarchy

    directory *Directory

    EventBus *events.Bus

    Processor *AgentProcessor

    MissionID string
}

func NewManager(
	bus *events.Bus,
) *Manager {

	registry := execution.NewRegistry()

	registry.Register(
		"WildfireDetectionAgent",
		&execution.SimulatedExecutor{},
	)

	registry.Register(
		"CommunicationAgent",
		&execution.SimulatedExecutor{},
	)

	registry.Register(
		"EvacuationCoordinator",
		&execution.SimulatedExecutor{},
	)

	return &Manager{

		directory: NewDirectory(),

		EventBus: bus,

		Processor: NewAgentProcessor(
			bus,
			registry,
		),
	}
}

func (m *Manager) Build(
    h *hierarchy.Hierarchy,
    missionID string,
) error {
m.MissionID = missionID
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

			m.directory.Register(runtimeAgent)

			if m.EventBus != nil {

				m.EventBus.Publish(events.Event{

					ID: uuid.NewString(),

					Time: time.Now(),
					MissionID: m.MissionID,

					Type: events.AgentCreated,

					Source: "RuntimeManager",

					Payload: events.AgentCreatedPayload{

						AgentID: runtimeAgent.ID(),

						Name: runtimeAgent.Name(),

						Domain: runtimeAgent.Domain(),

						Role: runtimeAgent.Role(),
					},
				})
			}
			/////////////////////////////////////////
			// Assign task before execution

			if m.EventBus != nil {

				m.EventBus.Publish(events.Event{

					ID: uuid.NewString(),

					Time: time.Now(),
					MissionID: m.MissionID,

					Type: events.AgentAssigned,

					Source: "RuntimeManager",

					Payload: events.AgentAssignmentPayload{

						AgentID: runtimeAgent.ID(),

						Domain: runtimeAgent.Domain(),

						Role: runtimeAgent.Role(),

						Task: "Execute assigned role",
					},
				})
			}

			// Start agent lifecycle

			runtimeAgent.Start()

			// Execute assigned task

			m.Processor.Process(runtimeAgent)

		}
	}

	return nil
}

func (m *Manager) Directory() *Directory {
	return m.directory
}
