package runtime

import (
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/situation"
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

	c.EventBus.Publish(
		events.NewEvent(
			events.SituationUpdated,
			c.Situation.MissionID,
			"Coordinator",
			events.SituationPayload{

				SituationID: c.Situation.ID,

				MissionID: c.Situation.MissionID,

				Type: c.Situation.Type,

				Severity: c.Situation.Severity,

				AffectedDomains: c.Situation.AffectedDomains,

				Description: c.Situation.Description,

				Status: string(c.Situation.Status),
			},
		),
	)
}
