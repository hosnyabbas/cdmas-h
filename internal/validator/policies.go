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

	// Existing coordinator policy
	switch intent.Coordinator {

	case "MedicalManagement":
		return fmt.Errorf(
			"MedicalManagement cannot coordinate evacuation missions",
		)

	case "CommunicationManagement":
		return fmt.Errorf(
			"CommunicationManagement cannot coordinate evacuation missions",
		)
	}

	// New policy: every activated domain must have roles
	if err := validateActivationRoles(intent); err != nil {
		return err
	}

	if err := validateRoleDomains(intent); err != nil {
		return err
	}

	if err := validateDeactivation(intent); err != nil {
		return err
	}

	for _, role := range intent.RequiredRoles {

		if !agentRegistry.RoleExists(role.RoleName) {
			return fmt.Errorf(
				"unknown role: %s",
				role.RoleName,
			)
		}
	}

	return nil
}

func validateActivationRoles(
	intent llm.ReorganizationIntent,
) error {

	for _, domain := range intent.ActivateDomains {

		found := false

		for _, role := range intent.RequiredRoles {
			if role.Domain == domain {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf(
				"activated domain %q has no required operational roles",
				domain,
			)
		}
	}

	return nil
}

func validateRoleDomains(
	intent llm.ReorganizationIntent,
) error {

	if len(intent.RequiredRoles) > 0 &&
		len(intent.ActivateDomains) == 0 {

		return fmt.Errorf(
			"required roles provided without activated domains",
		)
	}

	activated := make(map[string]bool)

	for _, d := range intent.ActivateDomains {
		activated[d] = true
	}

	for _, role := range intent.RequiredRoles {

		if !activated[role.Domain] {

			return fmt.Errorf(
				"role %s belongs to domain %s which is not activated",
				role.RoleName,
				role.Domain,
			)
		}
	}

	return nil
}
func validateDeactivation(
	intent llm.ReorganizationIntent,
) error {

	for _, d := range intent.DeactivateDomains {

		if d == intent.Coordinator {

			return fmt.Errorf(
				"cannot deactivate coordinator domain %s",
				d,
			)
		}
	}

	return nil
}
