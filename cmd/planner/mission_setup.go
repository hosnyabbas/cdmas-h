package main

import (
	"time"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/mission"
)

func CreateMissionAndApprove(
        proposal llm.OrganizationProposal,
        missionManager *mission.Manager,
        governance blockchain.Governance,
) *mission.Mission {

	currentMission := missionManager.CreateMission(
		proposal.Mission,
		proposal.Priority,
	)

	governance.RegisterMission(
		blockchain.MissionRecord{
			MissionID:   currentMission.ID,
			Description: currentMission.Description,
			Priority:    currentMission.Priority,
			CreatedAt:   time.Now(),
		},
	)

	governance.ApproveOrganization(
		currentMission.ID,
		proposal,
	)

	return currentMission
}
