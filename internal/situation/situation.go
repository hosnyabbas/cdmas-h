package situation

import (
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/events"
)

type Status string

const (
	Active   Status = "ACTIVE"
	Resolved Status = "RESOLVED"
)

type Situation struct {
	ID string

	MissionID string

	Type string

	Description string

	Severity string

	Status Status

	TriggerEvents []events.Event

	AffectedDomains []string

	CreatedAt time.Time

	UpdatedAt time.Time
}
