package blockchain

import (
	"github.com/hosny/CDHMAS/internal/llm"
)

type Governance interface {
	RegisterMission(
		mission MissionRecord,
	) error

	ApproveOrganization(
		proposal llm.OrganizationProposal,
	) error

	ApproveReorganization(
		intent llm.ReorganizationIntent,
	) error
}
