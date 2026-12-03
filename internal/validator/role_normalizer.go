package validator

import (
	"fmt"
	"strings"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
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

			normalized :=
        findClosestRole(
                role.RoleName,
                available,
        )

if normalized != role.RoleName {

        fmt.Printf(
                "OIE role normalization: %s -> %s\n",
                role.RoleName,
                normalized,
        )
}

proposal.RequiredRoles[i].RoleName = normalized
		}
	}
}

func findClosestRole(
	input string,
	roles []string,
) string {

	inputLower := strings.ToLower(input)

	// exact semantic fragments
	inputTokens := strings.Fields(
		strings.ReplaceAll(inputLower, "-", " "),
	)

	best := ""
	bestScore := 0


	for _, r := range roles {

		roleLower := strings.ToLower(r)

		roleClean :=
			strings.TrimSuffix(
				roleLower,
				"agent",
			)


		score := 0


		// token matching
		for _, token := range inputTokens {

			if strings.Contains(roleClean, token) {
				score++
			}
		}


		// important domain-independent keywords
		keywords := []string{
			"coordinator",
			"planner",
			"manager",
			"detector",
			"suppression",
			"medical",
			"ambulance",
			"evacuation",
		}


		for _, k := range keywords {

			if strings.Contains(inputLower,k) &&
				strings.Contains(roleClean,k) {

				score += 2
			}
		}


		if score > bestScore {

			bestScore = score
			best = r
		}
	}


	if best != "" {
		return best
	}


	// keep original for validator to reject
	return input
}
