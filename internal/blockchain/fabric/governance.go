package fabric

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/llm"
)

type Governance struct {
	client *Client
}

func NewGovernance(client *Client) *Governance {
	return &Governance{
		client: client,
	}
}

func (g *Governance) RegisterMission(
	mission blockchain.MissionRecord,
) (blockchain.GovernanceDecision, error) {

	payload, err := json.Marshal(mission)

	if err != nil {
		return blockchain.GovernanceDecision{}, err
	}

	_, err = g.client.Contract.SubmitTransaction(
		"RegisterMission",
		string(payload),
	)

	if err != nil {
		return blockchain.GovernanceDecision{
			Approved: false,
			Reason:   err.Error(),
		}, err
	}

	return blockchain.GovernanceDecision{

		Approved: true,

		Reason: "Mission registered",

		Timestamp: time.Now(),

		Contract: "OrganizationContract",

		Status: "COMMITTED",
	}, nil
}

func (g *Governance) ApproveOrganization(
	missionID string,
	proposal llm.OrganizationProposal,
) (blockchain.GovernanceDecision, error) {

	fabricProposal := ConvertOrganizationProposal(
		missionID,
		proposal,
	)
fmt.Println("Proposal ID:", fabricProposal.ProposalID)
	payload, err := json.Marshal(
		fabricProposal,
	)

	if err != nil {
		return blockchain.GovernanceDecision{}, err
	}

	result, err := g.client.Contract.SubmitTransaction(
		"SubmitOrganizationProposal",
		string(payload),
	)

	if err != nil {

		return blockchain.GovernanceDecision{

			Approved: false,

			Reason: err.Error(),
		}, err
	}

	return blockchain.GovernanceDecision{

		Approved: true,

		Reason: string(result),

		Timestamp: time.Now(),

		Contract: "OrganizationContract",

		Status: "COMMITTED",
	}, nil
}

func (g *Governance) ApproveReorganization(
	request blockchain.GovernanceRequest,
	intent llm.ReorganizationIntent,
) (blockchain.GovernanceDecision, error) {

	payload, err := json.Marshal(intent)

	if err != nil {
		return blockchain.GovernanceDecision{}, err
	}

	result, err := g.client.Contract.SubmitTransaction(
		"ApproveHierarchyReorganization",
		request.MissionID,
		string(payload),
	)

	if err != nil {

		return blockchain.GovernanceDecision{

			Approved: false,

			Reason: err.Error(),
		}, err
	}

	return blockchain.GovernanceDecision{

		Approved: true,

		Reason: string(result),

		Timestamp: time.Now(),

		Contract: "OrganizationContract",

		Status: "COMMITTED",
	}, nil
}

func (g *Governance) PrintAudit() {

	fmt.Println(
		"Fabric ledger audit available through blockchain events",
	)

}
