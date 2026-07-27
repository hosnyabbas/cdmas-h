package runtime

import (
	"time"

	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/situation"
)

type Coordinator struct {
	EventBus *events.Bus

	Situation *situation.Situation
}

func NewCoordinator(
	bus *events.Bus,
	s *situation.Situation,
) *Coordinator {

	return &Coordinator{

		EventBus: bus,

		Situation: s,
	}
}

func (c *Coordinator) ReceiveReport(
	report AgentReport,
) {

	if c.Situation == nil {
		return
	}

	c.Situation.UpdatedAt =
		time.Now()

	c.EventBus.Publish(events.Event{

		ID: uuid.NewString(),

		MissionID: c.Situation.MissionID,

		Time: time.Now(),

		Type: events.SituationUpdated,

		Source: "Coordinator",

		Payload: events.SituationPayload{

			SituationID: c.Situation.ID,

			MissionID: c.Situation.MissionID,

			Type: c.Situation.Type,

			Severity: c.Situation.Severity,

			AffectedDomains: c.Situation.AffectedDomains,

			Description: c.Situation.Description,

			Status: string(c.Situation.Status),
		},
	})
}
