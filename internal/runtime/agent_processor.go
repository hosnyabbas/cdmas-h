package runtime

import (
	"time"

	"github.com/google/uuid"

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
		AgentRunning,
		p.EventBus,
	)

	task, ok := msg.Payload.(Task)

	if ok {

		agent.CurrentTask =
			task.Description
	}

	// Simulated execution
	time.Sleep(
		100 * time.Millisecond,
	)

	agent.ChangeState(
		AgentFinished,
		p.EventBus,
	)

	if p.EventBus != nil {

		p.EventBus.Publish(events.Event{

			ID: uuid.NewString(),

			Time: time.Now(),

			Type: events.AgentStateChanged,

			Source: "AgentProcessor",

			Payload: events.AgentStatePayload{

				AgentID: agent.ID,

				Previous: string(AgentRunning),

				Current: string(AgentFinished),
			},
		})
	}
}
