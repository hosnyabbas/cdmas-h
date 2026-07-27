package runtime

import (
	"time"

	"github.com/google/uuid"

	agentpkg "github.com/hosny/CDHMAS/internal/agent"
	"github.com/hosny/CDHMAS/internal/events"
)

func (a *Agent) ChangeState(
	newState agentpkg.State,
	bus *events.Bus,
) {

	oldState := a.State()

	a.SetState(newState)

	if bus == nil {
		return
	}

	bus.Publish(events.Event{
		ID:     uuid.NewString(),
		Time:   time.Now(),
		Type:   events.AgentStateChanged,
		Source: a.ID(),

		Payload: events.AgentStatePayload{
			AgentID:  a.ID(),
			Previous: string(oldState),
			Current:  string(newState),
		},
	})
}