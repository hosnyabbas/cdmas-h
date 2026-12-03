package validator

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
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
