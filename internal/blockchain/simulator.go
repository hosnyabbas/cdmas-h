package blockchain

import (
	"time"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

type Simulator struct {
	Ledger *Ledger
	Policy *GovernancePolicy
}

func NewSimulator() *Simulator {

	return &Simulator{
		Ledger: NewLedger(),
		Policy: NewGovernancePolicy(),
	}
}

func (s *Simulator) RegisterMission(
	mission MissionRecord,
) (GovernanceDecision, error) {

	txID := s.Ledger.Record(
		mission.MissionID,
		"GovernanceContract",
		"RegisterMission",
		"MissionRegistered",
		mission,
	)

	return GovernanceDecision{
		Approved:      true,
		Reason:        "Mission registered",
		TransactionID: txID,
	}, nil
}


func (s *Simulator) ApproveOrganization(
	missionID string,
	proposal llm.OrganizationProposal,
) (GovernanceDecision, error) {

	if err := s.Policy.ValidateOrganization(proposal); err != nil {

		return GovernanceDecision{
			Approved: false,
			Reason: err.Error(),
		}, err
	}

	txID := s.Ledger.Record(
		missionID,
		"GovernanceContract",
		"ApproveOrganizationProposal",
		"OrganizationApproved",
		proposal,
	)

	return GovernanceDecision{
    Approved:      true,
    Reason:        "Organization approved",
    TransactionID: txID,
    Timestamp:     time.Now(),
    BlockNumber:   uint64(len(s.Ledger.Transactions)),
    Validator:     "SimulatorValidator",
    Contract:      "OrganizationContract",
    Status:        "COMMITTED",
}, nil
}


func (s *Simulator) ApproveReorganization(
    request GovernanceRequest,
    intent llm.ReorganizationIntent,
) (GovernanceDecision, error) {

	if err := s.Policy.ValidateReorganization(intent); err != nil {

		return GovernanceDecision{
			Approved: false,
			Reason: err.Error(),
		}, err
	}

	txID := s.Ledger.Record(
		request.MissionID,
		"GovernanceContract",
		"ApproveHierarchyReorganization",
		"ReorganizationApproved",
		intent,
	)

	return GovernanceDecision{
    Approved:      true,
    Reason:        "Reorganization approved",
    TransactionID: txID,
    Timestamp:     time.Now(),
    BlockNumber:   uint64(len(s.Ledger.Transactions)),
    Validator:     "SimulatorValidator",
    Contract:      "OrganizationContract",
    Status:        "COMMITTED",
}, nil
}

func (s *Simulator) PrintAudit() {

	s.Ledger.PrintAudit()

}