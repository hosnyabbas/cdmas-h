package runtime_test

import (
	"testing"

	agentpkg "github.com/hosny/CDHMAS/internal/agent"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/runtime"
)

func TestAgentExecution(t *testing.T) {

	bus := events.NewBus()

	sub := bus.Subscribe()

	agent := &runtime.Agent{
		BaseAgent: agentpkg.NewBaseAgent(
			"agent-001",
			"FireAgent",
			"IncidentResponder",
			"FireManagement",
		),

		Mailbox: runtime.NewMailbox(),

		Knowledge: make(map[string]any),
	}

	agent.Mailbox.Push(
		runtime.Message{
			Type: runtime.CommandMessage,

			Payload: runtime.Task{
				Description: "Assess explosion impact",
			},
		},
	)

	processor := runtime.NewAgentProcessor(bus)

	processor.Process(agent)

	if agent.State() != agentpkg.Completed {

		t.Fatalf(
			"expected Completed, got %s",
			agent.State(),
		)
	}

	event := <-sub

	if event.Type != events.AgentStateChanged {

		t.Fatalf(
			"expected AgentStateChanged",
		)
	}
}