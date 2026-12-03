package fabric

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/blockchain"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/logger"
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

	fabricProposal := convertOrganizationProposal(
		missionID,
		proposal,
	)

	logger.Infof("Proposal ID: %s", fabricProposal.ProposalID)

	payload, err := json.Marshal(
		fabricProposal,
	)

	if err != nil {
		return blockchain.GovernanceDecision{}, err
	}

	receipt, err := SubmitTransaction(
		g.client.Contract,
		"SubmitOrganizationProposal",
		string(payload),
	)

	if err != nil {

		return blockchain.GovernanceDecision{

			Approved: false,

			Reason: err.Error(),
		}, err
	}

	fmt.Println()
	fmt.Println("========== FABRIC RECEIPT ==========")
	fmt.Println("Transaction :", receipt.TransactionID)
	fmt.Println("Status      :", receipt.Status)
	fmt.Println("Block       :", receipt.BlockNumber)
	fmt.Println("Successful  :", receipt.Successful)
	fmt.Println("====================================")

	return blockchain.GovernanceDecision{

		Approved: receipt.Successful,

		Reason: fabricProposal.ProposalID,

		TransactionID: receipt.TransactionID,

		Timestamp: time.Now(),

		BlockNumber: receipt.BlockNumber,

		Contract: "OrganizationContract",

		Status: receipt.Status,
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
	////////////////////////////////
	receipt, err := SubmitTransaction(
		g.client.Contract,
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

	fmt.Println()
	fmt.Println("========== FABRIC RECEIPT ==========")
	fmt.Println("Transaction :", receipt.TransactionID)
	fmt.Println("Status      :", receipt.Status)
	fmt.Println("Block       :", receipt.BlockNumber)
	fmt.Println("Successful  :", receipt.Successful)
	fmt.Println("====================================")

	return blockchain.GovernanceDecision{

		Approved: receipt.Successful,

		Reason: "Hierarchy reorganization approved",

		TransactionID: receipt.TransactionID,

		Timestamp: time.Now(),

		BlockNumber: receipt.BlockNumber,

		Contract: "OrganizationContract",

		Status: receipt.Status,
	}, nil
	/////////////////////////////////////
}

func (g *Governance) PrintAudit() {
	logger.Infof("Fabric ledger audit available through blockchain events")
}
