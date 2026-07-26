package blockchain

import (
	"github.com/hosny/CDHMAS/internal/llm"
)

type Simulator struct {
	Ledger *Ledger
}

func NewSimulator() *Simulator {

	return &Simulator{
		Ledger: NewLedger(),
	}
}

func (s *Simulator) RegisterMission(
	mission MissionRecord,
) error {

	s.Ledger.Record(
		mission.MissionID,
		"GovernanceContract",
		"RegisterMission",
		"MissionRegistered",
		mission,
	)

	return nil
}

func (s *Simulator) ApproveOrganization(
	missionID string,
	proposal llm.OrganizationProposal,
) error {

	s.Ledger.Record(
		missionID,
		"GovernanceContract",
		"ApproveOrganizationProposal",
		"OrganizationApproved",
		proposal,
	)

	return nil
}

func (s *Simulator) ApproveReorganization(
	missionID string,
	intent llm.ReorganizationIntent,
) error {

	s.Ledger.Record(
		missionID,
		"GovernanceContract",
		"ApproveHierarchyReorganization",
		"ReorganizationApproved",
		intent,
	)

	return nil
}
