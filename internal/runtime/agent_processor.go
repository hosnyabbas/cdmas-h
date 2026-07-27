package runtime

import (
	"time"

	"github.com/google/uuid"
agentpkg "github.com/hosny/CDHMAS/internal/agent"
	"github.com/hosny/CDHMAS/internal/events"
)

type AgentProcessor struct {
	EventBus *events.Bus
}

func NewAgentProcessor(
	bus *events.Bus,
) *AgentProcessor {

	return &AgentProcessor{
		EventBus: bus,
	}
}

func (p *AgentProcessor) Process(
	agent *Agent,
) {

	msg, ok := agent.Mailbox.Pop()

	if !ok {
		return
	}

	agent.ChangeState(
    agentpkg.Running,
    p.EventBus,
)

	task, ok := msg.Payload.(Task)

	if ok {
		agent.CurrentTask = task.Description
	}

	// Simulated execution
	time.Sleep(100 * time.Millisecond)

	agent.ChangeState(
    agentpkg.Completed,
    p.EventBus,
)

	if p.EventBus != nil {

		p.EventBus.Publish(events.Event{

			ID: uuid.NewString(),

			Time: time.Now(),

			Type: events.AgentStateChanged,

			Source: "AgentProcessor",

			Payload: events.AgentStatePayload{

				AgentID: agent.ID(),

				Previous: string(agentpkg.Running),
Current: string(agentpkg.Completed),
			},
		})
	}
}