package runtime

import (
	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/intelligence"
)

// Process receives an operational event and updates the runtime state.
func (r *Runtime) Process(event events.Event) {

	assessment := r.Assessor.Assess(event)

	switch assessment.Action {

	case intelligence.Ignore:
		return

	case intelligence.LocalHandling:
		return

	case intelligence.Escalate:

		// Create a new situation if none exists.
		if r.State.CurrentSituation == nil {

			r.State.ActiveMissionID = event.MissionID

			r.State.CurrentSituation = r.Builder.NewFromAssessment(
				event,
				assessment.AffectedDomains,
				assessment.Reason,
				"HIGH",
			)

			if r.Dispatcher != nil {

				for _, domain := range assessment.AffectedDomains {

					task := Task{

						ID: uuid.NewString(),

						MissionID: event.MissionID,

						Description: assessment.Reason,

						Domain: domain,
					}

					dispatched :=
						r.Dispatcher.Dispatch(task)

					if dispatched {

					}
				}
			}

			r.EventBus.Publish(
				events.NewEventWithCorrelation(
					events.SituationCreated,
					event.MissionID,
					"runtime",
					event.CorrelationID,
					events.SituationPayload{
						SituationID:     r.State.CurrentSituation.ID,
						MissionID:       r.State.CurrentSituation.MissionID,
						Type:            r.State.CurrentSituation.Type,
						Severity:        r.State.CurrentSituation.Severity,
						AffectedDomains: r.State.CurrentSituation.AffectedDomains,
						Description:     r.State.CurrentSituation.Description,
						Status:          string(r.State.CurrentSituation.Status),
					},
				),
			)

			return
		}

		// Update the existing situation.
		r.Builder.AddEvent(
			r.State.CurrentSituation,
			event,
		)

		r.EventBus.Publish(
			events.NewEventWithCorrelation(
				events.SituationUpdated,
				event.MissionID,
				"runtime",
				event.CorrelationID,
				events.SituationPayload{
					SituationID:     r.State.CurrentSituation.ID,
					MissionID:       r.State.CurrentSituation.MissionID,
					Type:            r.State.CurrentSituation.Type,
					Severity:        r.State.CurrentSituation.Severity,
					AffectedDomains: r.State.CurrentSituation.AffectedDomains,
					Description:     r.State.CurrentSituation.Description,
					Status:          string(r.State.CurrentSituation.Status),
				},
			),
		)
	}
}
