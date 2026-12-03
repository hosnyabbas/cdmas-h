package validator

import (
	"fmt"
	"strings"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func ValidateIntent(
	intent llm.ReorganizationIntent,
	registry *config.DomainRegistry,
) error {

	if strings.TrimSpace(intent.Reason) == "" {
		return fmt.Errorf("missing reason")
	}

	for _, d := range intent.ActivateDomains {

		if !registry.Exists(d) {
			return fmt.Errorf(
				"unknown activation domain: %s",
				d,
			)
		}

	}

	for _, d := range intent.DeactivateDomains {

		if !registry.Exists(d) {
			return fmt.Errorf(
				"unknown deactivation domain: %s",
				d,
			)
		}

	}

	if !registry.Exists(intent.Coordinator) {

		return fmt.Errorf(
			"unknown coordinator: %s",
			intent.Coordinator,
		)

	}

	return nil
}
