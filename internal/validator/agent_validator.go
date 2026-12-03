package validator

import (
	"fmt"
	"strings"

	"github.com/hosnyabbas/cdmas-h/internal/config"
)

func ValidateAgents(
	agents []config.Agent,
	domainRegistry *config.DomainRegistry,
) error {

	errs := &ValidationError{}

	ids := make(map[string]bool)

	for _, agent := range agents {

		// Check ID
		if strings.TrimSpace(agent.ID) == "" {
			errs.Add("agent ID is empty")
		}

		// Check duplicate ID
		if ids[agent.ID] {
			errs.Add(
				fmt.Sprintf(
					"duplicate agent ID: %s",
					agent.ID,
				),
			)
		}

		ids[agent.ID] = true

		// Check name
		if strings.TrimSpace(agent.Name) == "" {
			errs.Add(
				fmt.Sprintf(
					"agent %s has empty name",
					agent.ID,
				),
			)
		}

		// Check domain
		if strings.TrimSpace(agent.Domain) == "" {

			errs.Add(
				fmt.Sprintf(
					"agent %s has no domain",
					agent.ID,
				),
			)

		} else if !domainRegistry.Exists(agent.Domain) {

			errs.Add(
				fmt.Sprintf(
					"agent %s references unknown domain %s",
					agent.ID,
					agent.Domain,
				),
			)
		}

		// Check role
		if strings.TrimSpace(agent.Role) == "" {

			errs.Add(
				fmt.Sprintf(
					"agent %s has no role",
					agent.ID,
				),
			)
		}

		// Check capabilities
		if len(agent.Capabilities) == 0 {

			errs.Add(
				fmt.Sprintf(
					"agent %s has no capabilities",
					agent.ID,
				),
			)
		}
	}

	if errs.HasErrors() {
		return errs
	}

	return nil
}
