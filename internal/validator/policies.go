package validator

import (
	"fmt"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/llm"
)

func ValidateOrganizationPolicy(
	intent llm.ReorganizationIntent,
	agentRegistry *config.AgentRegistry,
) error {

	// Structural validation only:
	// verify that requested roles exist

	for _, role := range intent.RequiredRoles {

		if !agentRegistry.RoleExists(
			role.RoleName,
		) {

			return fmt.Errorf(
				"unknown role: %s",
				role.RoleName,
			)
		}
	}

	return nil
}
