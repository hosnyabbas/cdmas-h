package blockchain

import (
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

type Governance interface {

	RegisterMission(
		mission MissionRecord,
	) (GovernanceDecision, error)


	ApproveOrganization(
		missionID string,
		proposal llm.OrganizationProposal,
	) (GovernanceDecision, error)


	ApproveReorganization(
    request GovernanceRequest,
    intent llm.ReorganizationIntent,
) (GovernanceDecision, error)

PrintAudit()
}