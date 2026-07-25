package blockchain

import (
	"time"
)

type Transaction struct {
	ID string

	Type string

	Timestamp time.Time

	Payload any

	Status string
}

type MissionRecord struct {
	MissionID string

	Description string

	Priority string

	CreatedAt time.Time
}

type GovernanceRequest struct {
	MissionID string

	Action string

	Proposal any

	Timestamp time.Time
}

type GovernanceDecision struct {
	Approved bool

	Reason string

	TransactionID string
}
