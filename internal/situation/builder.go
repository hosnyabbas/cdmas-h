package situation

import (
	"time"

	"github.com/google/uuid"
	"github.com/hosnyabbas/cdmas-h/internal/events"
)

type Builder struct{}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) NewFromAssessment(
	event events.Event,
	affectedDomains []string,
	description string,
	severity string,
) *Situation {

	now := time.Now()

	return &Situation{
		ID: uuid.NewString(),

		MissionID: event.MissionID,

		Type: string(event.Type),

		Description: description,

		Severity: severity,

		Status: Active,

		TriggerEvents: []events.Event{
			event,
		},

		AffectedDomains: affectedDomains,

		CreatedAt: now,

		UpdatedAt: now,
	}
}

func (b *Builder) AddEvent(
	s *Situation,
	event events.Event,
) {

	s.TriggerEvents = append(
		s.TriggerEvents,
		event,
	)

	s.UpdatedAt = time.Now()
}
