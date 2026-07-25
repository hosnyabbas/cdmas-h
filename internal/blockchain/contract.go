package blockchain

type OrganizationContract struct {
	Ledger *Ledger
}

func NewOrganizationContract(
	ledger *Ledger,
) *OrganizationContract {

	return &OrganizationContract{
		Ledger: ledger,
	}
}

func (c *OrganizationContract) ApproveReorganization(
	request GovernanceRequest,
) GovernanceDecision {

	tx :=
		c.Ledger.Record(
			"ReorganizationApproved",
			request,
		)

	return GovernanceDecision{

		Approved: true,

		Reason: "Governance rules satisfied",

		TransactionID: tx,
	}
}
