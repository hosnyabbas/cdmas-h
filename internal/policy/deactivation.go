package policy

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func (e *Engine) ValidateDeactivation(
	intent llm.ReorganizationIntent,
) error {

	for _, domain := range intent.DeactivateDomains {

		if domain == intent.Coordinator {

			if e.policies.Coordinator.CannotBeDeactivated {

				return fmt.Errorf(
					"cannot deactivate coordinator domain %s",
					domain,
				)
			}
		}
	}

	if !e.policies.Deactivation.AllowEmptyHierarchy {

		if len(intent.DeactivateDomains) > 0 &&
			len(intent.ActivateDomains) == 0 &&
			intent.Coordinator == "" {

			return fmt.Errorf(
				"reorganization cannot result in empty hierarchy",
			)
		}
	}

	return nil
}
