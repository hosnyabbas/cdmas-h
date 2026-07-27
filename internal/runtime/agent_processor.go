package runtime

import (
	
    "github.com/hosny/CDHMAS/internal/execution"
	agentpkg "github.com/hosny/CDHMAS/internal/agent"
	"github.com/hosny/CDHMAS/internal/events"
)

type AgentProcessor struct {
    EventBus *events.Bus

    Registry *execution.Registry
}

func NewAgentProcessor(
    bus *events.Bus,
    registry *execution.Registry,
) *AgentProcessor {

    return &AgentProcessor{
        EventBus: bus,
        Registry: registry,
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
	executionTask := agentpkg.Task{
    ID: task.ID,

    Name: task.Role,

    Description: task.Description,

    CreatedBy: "runtime",
}

executor, ok := p.Registry.Get(task.Role)

if !ok {

    agent.ChangeState(
        agentpkg.Failed,
        p.EventBus,
    )

    return
}

if err := executor.Execute(executionTask); err != nil {

    agent.ChangeState(
        agentpkg.Failed,
        p.EventBus,
    )

    return
}

agent.ChangeState(
    agentpkg.Completed,
    p.EventBus,
)
////////////////////////////////////////////////
	if p.EventBus != nil {

		
	}
}