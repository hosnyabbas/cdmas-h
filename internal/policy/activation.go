package policy

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func (e *Engine) ValidateActivation(
	intent llm.ReorganizationIntent,
) error {

	if e.policies.Activation.RequireRoles {

		if err := validateActivationRoles(intent); err != nil {
			return err
		}
	}

	if e.policies.Activation.RequireDomain {

		if err := validateRoleDomains(intent); err != nil {
			return err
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
