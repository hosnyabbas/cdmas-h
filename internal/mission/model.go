package mission

import "time"

type Status string

const (
	StatusCreated Status = "Created"

	StatusActive Status = "Active"

	StatusCompleted Status = "Completed"

	StatusFailed Status = "Failed"
)

type Mission struct {
	ID string

	Description string

	Priority string

	Status Status

	CreatedAt time.Time

	CompletedAt time.Time
}
