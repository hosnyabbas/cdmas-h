package runtime_test

import (
	"testing"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/runtime"
)

func TestAgentExecution(t *testing.T) {

	bus := events.NewBus()

	sub := bus.Subscribe()

	agent := &runtime.Agent{

		ID: "agent-001",

		Name: "FireAgent",

		Domain: "FireManagement",

		Status: runtime.AgentIdle,

		Mailbox: runtime.NewMailbox(),
	}

	agent.Mailbox.Push(
		runtime.Message{

			Type: runtime.CommandMessage,

			Payload: runtime.Task{

				Description: "Assess explosion impact",
			},
		},
	)

	processor :=
		runtime.NewAgentProcessor(bus)

	processor.Process(agent)

	if agent.Status != runtime.AgentFinished {

		t.Fatalf(
			"expected Finished, got %s",
			agent.Status,
		)
	}

	event := <-sub

	if event.Type != events.AgentStateChanged {

		t.Fatalf(
			"expected AgentStateChanged",
		)
	}
}
