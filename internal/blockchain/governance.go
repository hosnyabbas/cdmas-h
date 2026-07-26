package blockchain

import (
	"github.com/hosny/CDHMAS/internal/llm"
)

type Governance interface {
	RegisterMission(
		mission MissionRecord,
	) error

	ApproveOrganization(
		missionID string,
		proposal llm.OrganizationProposal,
	) error

	ApproveReorganization(
		missionID string,
		intent llm.ReorganizationIntent,
	) error
}
