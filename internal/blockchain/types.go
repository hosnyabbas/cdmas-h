package blockchain

import "time"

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

    Timestamp time.Time

    BlockNumber uint64

    Validator string

    Contract string

    Status string
}
