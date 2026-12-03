package blockchain

import (
    "time"

    "github.com/hosnyabbas/cdmas-h/internal/llm"
)

type OrganizationContract struct {
	Ledger *Ledger
	Policy *GovernancePolicy
}

func NewOrganizationContract(
	ledger *Ledger,
) *OrganizationContract {

	return &OrganizationContract{
		Ledger: ledger,
		Policy: NewGovernancePolicy(),
	}
}

func (c *OrganizationContract) ApproveOrganization(
	missionID string,
	proposal llm.OrganizationProposal,
) (GovernanceDecision, error) {

	if err := c.Policy.ValidateOrganization(proposal); err != nil {

		return GovernanceDecision{
			Approved: false,
			Reason:   err.Error(),
		}, err
	}

	txID := c.Ledger.Record(
		missionID,
		"GovernanceContract",
		"ApproveOrganizationProposal",
		"OrganizationApproved",
		proposal,
	)

	return GovernanceDecision{
    Approved:      true,
    Reason:        "Organization satisfies governance policies",
    TransactionID: txID,
    Timestamp:     time.Now(),
    BlockNumber:   uint64(len(c.Ledger.Transactions)),
    Validator:     "GovernanceContract",
    Contract:      "OrganizationContract",
    Status:        "COMMITTED",
}, nil
}

func (c *OrganizationContract) ApproveReorganization(
	request GovernanceRequest,
	intent llm.ReorganizationIntent,
) (GovernanceDecision, error) {

	if err := c.Policy.ValidateReorganization(intent); err != nil {

		return GovernanceDecision{
			Approved: false,
			Reason:   err.Error(),
		}, err
	}

	txID := c.Ledger.Record(
		request.MissionID,
		"GovernanceContract",
		request.Action,
		"ReorganizationApproved",
		intent,
	)

	return GovernanceDecision{
    Approved:      true,
    Reason:        "Reorganization satisfies governance policies",
    TransactionID: txID,
    Timestamp:     time.Now(),
    BlockNumber:   uint64(len(c.Ledger.Transactions)),
    Validator:     "GovernanceContract",
    Contract:      "OrganizationContract",
    Status:        "COMMITTED",
}, nil
}
