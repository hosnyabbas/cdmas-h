package main

import (
	"time"
    "fmt"
	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/mission"
	"github.com/hosny/CDHMAS/internal/events"
)

func CreateMissionAndApprove(
    proposal llm.OrganizationProposal,
    missionManager *mission.Manager,
    governance blockchain.Governance,
    eventBus *events.Bus,
) *mission.Mission {

	currentMission := missionManager.CreateMission(
		proposal.Mission,
		proposal.Priority,
	)

eventBus.Publish(
        events.NewEvent(
                events.MissionCreated,
                currentMission.ID,
                "MissionManager",
                currentMission,
        ),
)

	governance.RegisterMission(
		blockchain.MissionRecord{
			MissionID:   currentMission.ID,
			Description: currentMission.Description,
			Priority:    currentMission.Priority,
			CreatedAt:   time.Now(),
		},
	)

eventBus.Publish(
        events.NewEvent(
                events.BlockchainTransactionCreated,
                currentMission.ID,
                "BlockchainGovernance",
                map[string]any{
                        "status":  "MISSION_REGISTERED",
                        "contract": "OrganizationContract",
                },
        ),
)


	decision, err := governance.ApproveOrganization(
        currentMission.ID,
        proposal,
)

if err != nil {
        fmt.Println("Blockchain governance rejected organization:", err)
        return nil
}

fmt.Println("\n========== BLOCKCHAIN RECEIPT ==========")
fmt.Println("Status       :", decision.Status)
fmt.Println("Contract     :", decision.Contract)
fmt.Println("Validator    :", decision.Validator)
fmt.Println("Block        :", decision.BlockNumber)
fmt.Println("Transaction  :", decision.TransactionID)
fmt.Println("Timestamp    :", decision.Timestamp.Format(time.RFC3339))
fmt.Println("Decision     :", decision.Approved)
fmt.Println("Reason       :", decision.Reason)
fmt.Println("========================================")

eventBus.Publish(
        events.NewEvent(
                events.GovernanceDecisionCommitted,
                currentMission.ID,
                "BlockchainGovernance",
                decision,
        ),
)


	return currentMission
}
