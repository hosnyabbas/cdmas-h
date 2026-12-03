package runtime_test

import (
	"testing"

	agentpkg "github.com/hosnyabbas/cdmas-h/internal/agent"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/execution"
	"github.com/hosnyabbas/cdmas-h/internal/runtime"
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
				Role:        "IncidentResponder",
			},
		},
	)

	registry := execution.NewRegistry()
	registry.Register(
		"IncidentResponder",
		&execution.SimulatedExecutor{},
	)
	processor := runtime.NewAgentProcessor(
		bus,
		registry,
		"test-mission",
	)

	processor.Process(agent)

	if agent.State() != agentpkg.Completed {

		t.Fatalf(
			"expected Completed, got %s",
			agent.State(),
		)
	}

	eventsReceived := []events.Event{}

for i := 0; i < 6; i++ {

        eventsReceived = append(
                eventsReceived,
                <-sub,
        )
}


expected := []events.EventType{

        events.TaskAssigned,

        events.AgentStateChanged,

        events.AgentStarted,

        events.AgentReportGenerated,

        events.AgentStateChanged,

        events.AgentCompleted,
}


for i, e := range expected {

        if eventsReceived[i].Type != e {

                t.Fatalf(
                        "expected event %d to be %s, got %s",
                        i,
                        e,
                        eventsReceived[i].Type,
                )
        }
}
}
