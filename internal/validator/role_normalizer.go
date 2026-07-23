package validator

import (
	"strings"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/llm"
)

func NormalizeRoles(
	proposal *llm.OrganizationProposal,
	registry *config.AgentRegistry,
) {

	available := registry.Roles()

	for i, role := range proposal.RequiredRoles {

		found := false

		for _, r := range available {

			if role.RoleName == r {
				found = true
				break
			}

		}

		if !found {

			proposal.RequiredRoles[i].RoleName =
				findClosestRole(
					role.RoleName,
					available,
				)
		}
	}
}

func findClosestRole(
	input string,
	roles []string,
) string {

	input = strings.ToLower(input)

	for _, r := range roles {

		name := strings.ToLower(r)

		if strings.Contains(
			input,
			strings.TrimSuffix(name, "agent"),
		) {

			return r
		}
	}

	// fallback
	return roles[0]
}
