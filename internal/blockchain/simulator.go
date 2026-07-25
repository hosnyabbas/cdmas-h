package blockchain

import (
	"time"

	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/llm"
)

type Simulator struct {
	Transactions []Transaction
}

func NewSimulator() *Simulator {

	return &Simulator{
		Transactions: make([]Transaction, 0),
	}
}

func (s *Simulator) RegisterMission(
	mission MissionRecord,
) error {

	tx := Transaction{

		ID: uuid.NewString(),

		Type: "MissionRegistered",

		Timestamp: time.Now(),

		Payload: mission,

		Status: "APPROVED",
	}

	s.Transactions =
		append(
			s.Transactions,
			tx,
		)

	return nil
}

func (s *Simulator) ApproveOrganization(
	proposal llm.OrganizationProposal,
) error {

	tx := Transaction{

		ID: uuid.NewString(),

		Type: "OrganizationApproved",

		Timestamp: time.Now(),

		Payload: proposal,

		Status: "APPROVED",
	}

	s.Transactions =
		append(
			s.Transactions,
			tx,
		)

	return nil
}

func (s *Simulator) ApproveReorganization(
	intent llm.ReorganizationIntent,
) error {

	tx := Transaction{

		ID: uuid.NewString(),

		Type: "ReorganizationApproved",

		Timestamp: time.Now(),

		Payload: intent,

		Status: "APPROVED",
	}

	s.Transactions =
		append(
			s.Transactions,
			tx,
		)

	return nil
}
