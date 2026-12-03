package runtime

import (
	agentpkg "github.com/hosnyabbas/cdmas-h/internal/agent"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/execution"
)

type AgentProcessor struct {
	EventBus  *events.Bus
	Registry  *execution.Registry
	MissionID string
}

func NewAgentProcessor(
	bus *events.Bus,
	registry *execution.Registry,
	missionID string,
) *AgentProcessor {

	return &AgentProcessor{
		EventBus:  bus,
		Registry:  registry,
		MissionID: missionID,
	}
}

func (p *AgentProcessor) Process(agent *Agent) {

	msg, ok := agent.Mailbox.Pop()

	if !ok {
		return
	}

	


	task, ok := msg.Payload.(Task)

	if !ok {
		return
	}


	agent.CurrentTask = task.Description


	if p.EventBus != nil {

		p.EventBus.Publish(
			events.NewEventWithCorrelation(
				events.TaskAssigned,
				p.MissionID,
				"Dispatcher",
				"",
				events.AgentPayload{
					AgentID: agent.ID(),
					Domain:  agent.Domain(),
					Role:    agent.Role(),
				},
			),
		)
	}

// Agent starts execution
	agent.ChangeState(
		agentpkg.Running,
		p.EventBus,
		p.MissionID,
	)

	if p.EventBus != nil {

		p.EventBus.Publish(
			events.NewEventWithCorrelation(
				events.AgentStarted,
				p.MissionID,
				"AgentProcessor",
				"",
				events.AgentPayload{
					AgentID: agent.ID(),
					Domain:  agent.Domain(),
					Role:    agent.Role(),
				},
			),
		)
	}
	// Execute task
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
			p.MissionID,
		)

		return
	}


	if err := executor.Execute(executionTask); err != nil {

        agent.ChangeState(
                agentpkg.Failed,
                p.EventBus,
                p.MissionID,
        )

        return
}


if p.EventBus != nil {

        p.EventBus.Publish(
                events.NewEventWithCorrelation(
                        events.AgentReportGenerated,
                        p.MissionID,
                        "AgentProcessor",
                        "",
                        events.AgentReportPayload{

                                AgentID: agent.ID(),

                                Domain: agent.Domain(),

                                Role: agent.Role(),

                                Task: task.Description,

                                Result: "Task completed successfully",
                        },
                ),
        )
}


agent.ChangeState(
        agentpkg.Completed,
        p.EventBus,
        p.MissionID,
)


	if p.EventBus != nil {

		p.EventBus.Publish(
			events.NewEventWithCorrelation(
				events.AgentCompleted,
				p.MissionID,
				"AgentProcessor",
				"",
				events.AgentPayload{
					AgentID: agent.ID(),
					Domain:  agent.Domain(),
					Role:    agent.Role(),
				},
			),
		)
	}
}