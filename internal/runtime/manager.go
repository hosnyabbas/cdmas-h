package runtime

import (
	"fmt"
	"sync"

	"github.com/google/uuid"

	agentpkg "github.com/hosnyabbas/cdmas-h/internal/agent"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/execution"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
)

type Manager struct {
	Hierarchy *hierarchy.Hierarchy

	directory *Directory

	EventBus *events.Bus

	Processor *AgentProcessor

	MissionID string

	mu      sync.Mutex
	agents  []*Agent
	stopped bool
}

func NewManager(bus *events.Bus) *Manager {
	registry := execution.NewRegistry()

	registry.Register("WildfireDetectionAgent", &execution.SimulatedExecutor{})
	registry.Register("FireSuppressionAgent", &execution.SimulatedExecutor{})
	registry.Register("EvacuationCoordinator", &execution.SimulatedExecutor{})
	registry.Register("RoutePlannerAgent", &execution.SimulatedExecutor{})
	registry.Register("CommunicationAgent", &execution.SimulatedExecutor{})

	return &Manager{
		directory: NewDirectory(),
		EventBus:  bus,
		Processor: NewAgentProcessor(bus, registry, ""),
	}
}

func (m *Manager) Build(h *hierarchy.Hierarchy, missionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped {
		return fmt.Errorf("cannot build runtime: manager has been stopped")
	}
	if h == nil {
		return fmt.Errorf("cannot build runtime: hierarchy is nil")
	}

	m.MissionID = missionID
	m.Processor.MissionID = missionID

	for _, node := range h.Nodes {
		fmt.Printf("Activated domain: %s\n", node.Domain)

		for _, cfg := range node.Agents {
			runtimeAgent := &Agent{
				BaseAgent: agentpkg.NewBaseAgent(
					cfg.ID,
					cfg.Name,
					cfg.Role,
					node.Domain,
				),
				Mailbox:   NewMailbox(),
				Knowledge: make(map[string]any),
			}

			// Track the agent before starting its lifecycle.
			m.agents = append(m.agents, runtimeAgent)
			m.directory.Register(runtimeAgent)

			if m.EventBus != nil {
				m.EventBus.Publish(
					events.NewEvent(
						events.AgentCreated,
						m.MissionID,
						"RuntimeManager",
						events.AgentCreatedPayload{
							AgentID: runtimeAgent.ID(),
							Name:    runtimeAgent.Name(),
							Domain:  runtimeAgent.Domain(),
							Role:    runtimeAgent.Role(),
						},
					),
				)
			}

			if m.EventBus != nil {
				m.EventBus.Publish(
					events.NewEvent(
						events.AgentAssigned,
						m.MissionID,
						"RuntimeManager",
						events.AgentAssignmentPayload{
							AgentID: runtimeAgent.ID(),
							Domain:  runtimeAgent.Domain(),
							Role:    runtimeAgent.Role(),
							Task:    "Execute assigned role",
						},
					),
				)
			}

			runtimeAgent.Mailbox.Push(
				Message{
					Type: "Task",
					Payload: Task{
						ID:          uuid.NewString(),
						Role:        runtimeAgent.Role(),
						Description: "Execute assigned role",
					},
				},
			)

			runtimeAgent.Start()
			m.Processor.Process(runtimeAgent)
		}
	}

	return nil
}

// Stop prevents further builds and waits for all agents created by this
// manager to complete their lifecycle shutdown. Repeated calls are safe.
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped {
		return
	}

	m.stopped = true

	for _, runtimeAgent := range m.agents {
		runtimeAgent.Stop()
	}
}

func (m *Manager) Directory() *Directory {
	return m.directory
}
