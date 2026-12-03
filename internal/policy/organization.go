package policy

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func (e *Engine) ValidateOrganization(
	intent llm.ReorganizationIntent,
) error {

	if e.policies.Organization.RequireReason {

		if intent.Reason == "" {

			return fmt.Errorf(
				"reorganization reason is required",
			)
		}
	}

	if e.policies.Organization.RequirePriority {

		if intent.Priority == "" {

			return fmt.Errorf(
				"priority is required",
			)
		}
	}

	if e.policies.Organization.RequireCoordinator {

		if intent.Coordinator == "" {

			return fmt.Errorf(
				"coordinator is required",
			)
		}
	}

	return nil
}
