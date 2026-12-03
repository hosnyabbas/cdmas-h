package runtime

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/intelligence"
)

// Process receives an operational event and updates the runtime state.
//
// Situation lifecycle events are critical notifications. Publication errors
// are returned to the caller. A publication failure does not roll back a
// situation that has already been created or updated.
func (r *Runtime) Process(event events.Event) error {
	assessment := r.Assessor.Assess(event)

	switch assessment.Action {
	case intelligence.Ignore:
		return nil

	case intelligence.LocalHandling:
		return nil

	case intelligence.Escalate:
		if r.EventBus == nil {
			return fmt.Errorf(
				"cannot publish situation event for mission %q: event bus is nil",
				event.MissionID,
			)
		}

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
						ID:          uuid.NewString(),
						MissionID:   event.MissionID,
						Description: assessment.Reason,
						Domain:      domain,
					}

					r.Dispatcher.Dispatch(task)
				}
			}

			err := r.EventBus.Publish(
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
			if err != nil {
				return fmt.Errorf(
					"publish %s for mission %q: %w",
					events.SituationCreated,
					event.MissionID,
					err,
				)
			}

			return nil
		}

		// Update the existing situation.
		r.Builder.AddEvent(
			r.State.CurrentSituation,
			event,
		)

		err := r.EventBus.Publish(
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
		if err != nil {
			return fmt.Errorf(
				"publish %s for mission %q: %w",
				events.SituationUpdated,
				event.MissionID,
				err,
			)
		}
	}

	return nil
}
