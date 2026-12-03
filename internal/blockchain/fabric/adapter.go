package fabric

import (
	"fmt"
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

type organizationProposal struct {
	ProposalID string `json:"proposal_id"`

	MissionID string `json:"mission_id"`

	Coordinator string `json:"coordinator"`

	Domains []string `json:"domains"`

	Roles []string `json:"roles"`

	Status string `json:"status"`

	Timestamp string `json:"timestamp"`
}

func convertOrganizationProposal(
	missionID string,
	proposal llm.OrganizationProposal,
) organizationProposal {

	roles := make([]string, 0)

	for _, r := range proposal.RequiredRoles {

		roles = append(
			roles,
			fmt.Sprintf(
				"%s@%s",
				r.RoleName,
				r.Domain,
			),
		)
	}

	return organizationProposal{

		ProposalID: fmt.Sprintf(
			"%d",
			time.Now().UnixNano(),
		),

		MissionID: missionID,

		Coordinator: proposal.CoordinatorDomain,

		Domains: proposal.RequiredDomains,

		Roles: roles,

		Status: "SUBMITTED",

		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}
