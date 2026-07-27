package runtime

import (
	"time"

	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/events"
)

func (a *Agent) ChangeState(
	newState AgentStatus,
	bus *events.Bus,
) {

	oldState := a.Status

	a.Status = newState

	if bus == nil {
		return
	}

	bus.Publish(events.Event{

		ID: uuid.NewString(),

		Time: time.Now(),

		Type: events.AgentStateChanged,

		Source: "RuntimeAgent",

		Payload: events.AgentStatePayload{

			AgentID: a.ID,

			Previous: string(oldState),

			Current: string(newState),
		},
	})
}
