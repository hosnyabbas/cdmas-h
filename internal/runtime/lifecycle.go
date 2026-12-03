package runtime

import (
	agentpkg "github.com/hosnyabbas/cdmas-h/internal/agent"
	"github.com/hosnyabbas/cdmas-h/internal/events"
)

func (a *Agent) ChangeState(
	newState agentpkg.State,
	bus *events.Bus,
	missionID string,
) {

	oldState := a.State()

	a.SetState(newState)

	if bus == nil {
		return
	}

	bus.Publish(
		events.NewEvent(
			events.AgentStateChanged,
			missionID,
			a.ID(),
			events.AgentStatePayload{
				AgentID:  a.ID(),
				Previous: string(oldState),
				Current:  string(newState),
			},
		),
	)
}
