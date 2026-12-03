package policy

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func (e *Engine) ValidateCoordinator(
	intent llm.ReorganizationIntent,
	mission string,
) error {

	rule, exists := e.policies.Coordinator.MissionRules[mission]

	if !exists {
		return nil
	}

	for _, forbidden := range rule.Forbidden {

		if intent.Coordinator == forbidden {

			return fmt.Errorf(
				"domain %s is forbidden as coordinator for mission %s",
				forbidden,
				mission,
			)
		}
	}

	if len(rule.Allowed) > 0 {

		allowed := false

		for _, domain := range rule.Allowed {

			if intent.Coordinator == domain {
				allowed = true
			}
		}

		if !allowed {

			return fmt.Errorf(
				"domain %s is not allowed as coordinator for mission %s",
				intent.Coordinator,
				mission,
			)
		}
	}

	return nil
}
