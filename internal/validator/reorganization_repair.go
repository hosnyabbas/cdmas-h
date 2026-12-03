package validator

import (
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func RepairIntent(
	intent *llm.ReorganizationIntent,
	agentRegistry *config.AgentRegistry,
) []string {

	var repairs []string

	//--------------------------------------------------
	// Ensure reason exists
	//--------------------------------------------------

	if intent.Reason == "" {

		intent.Reason =
			"Autonomous reorganization generated from current mission situation"

		repairs = append(
			repairs,
			"added missing reason",
		)
	}

	//--------------------------------------------------
	// Remove duplicate activated domains
	//--------------------------------------------------

	seen := make(map[string]bool)
	activated := make([]string, 0)

	for _, domain := range intent.ActivateDomains {

		if seen[domain] {
			repairs = append(
				repairs,
				"removed duplicate activated domain "+domain,
			)
			continue
		}

		seen[domain] = true
		activated = append(
			activated,
			domain,
		)
	}

	intent.ActivateDomains = activated

	//--------------------------------------------------
	// Remove duplicate deactivated domains
	//--------------------------------------------------

	seen = make(map[string]bool)

	deactivated := make([]string, 0)

	for _, domain := range intent.DeactivateDomains {

		if seen[domain] {

			repairs = append(
				repairs,
				"removed duplicate deactivated domain "+domain,
			)

			continue
		}

		seen[domain] = true

		deactivated = append(
			deactivated,
			domain,
		)
	}

	intent.DeactivateDomains = deactivated

	//--------------------------------------------------
	// Ensure coordinator is activated
	//--------------------------------------------------

	if intent.Coordinator != "" {

		found := false

		for _, domain := range intent.ActivateDomains {

			if domain == intent.Coordinator {

				found = true
				break
			}
		}

		if !found {

			intent.ActivateDomains = append(
				intent.ActivateDomains,
				intent.Coordinator,
			)

			repairs = append(
				repairs,
				"added coordinator domain to activated domains",
			)
		}
	}

	//--------------------------------------------------
	// Ensure every required role's domain is activated
	//--------------------------------------------------

	for _, role := range intent.RequiredRoles {

		if role.Domain == "" {
			continue
		}

		found := false

		for _, domain := range intent.ActivateDomains {

			if domain == role.Domain {

				found = true
				break
			}
		}

		if !found {

			intent.ActivateDomains = append(
				intent.ActivateDomains,
				role.Domain,
			)

			repairs = append(
				repairs,
				"activated domain "+role.Domain+
					" required by role "+role.RoleName,
			)
		}
	}

	//--------------------------------------------------
	// Remove domains that appear in both lists
	//--------------------------------------------------

	active := make(map[string]bool)

	for _, d := range intent.ActivateDomains {

		active[d] = true
	}

	filtered := make([]string, 0)

	for _, d := range intent.DeactivateDomains {

		if active[d] {

			repairs = append(
				repairs,
				"removed conflicting deactivation "+d,
			)

			continue
		}

		filtered = append(
			filtered,
			d,
		)
	}

	intent.DeactivateDomains = filtered

	//--------------------------------------------------
	// Remove invalid role assignments
	//--------------------------------------------------

	validRoles := make([]llm.RoleAssignment, 0)

	for _, role := range intent.RequiredRoles {

		if role.RoleName == "" || role.Domain == "" {

			repairs = append(
				repairs,
				"removed empty role assignment",
			)

			continue
		}

		validRoles = append(
			validRoles,
			role,
		)
	}

	intent.RequiredRoles = validRoles

	//--------------------------------------------------
	// Ensure every activated domain has an operational role
	//--------------------------------------------------

	for _, domain := range intent.ActivateDomains {

		hasRole := false

		for _, role := range intent.RequiredRoles {

			if role.Domain == domain {
				hasRole = true
				break
			}
		}

		if hasRole {
			continue
		}

		agents := agentRegistry.FindByDomain(domain)

		if len(agents) == 0 {

			repairs = append(
				repairs,
				"no registered agents available for "+domain,
			)

			continue
		}

		agent := agents[0]

		// Prefer coordinator capability when repairing coordinator domain
		if domain == intent.Coordinator {

			for _, candidate := range agents {

				if candidate.Role == "EvacuationCoordinator" {

					agent = candidate
					break
				}
			}
		}

		intent.RequiredRoles = append(
			intent.RequiredRoles,
			llm.RoleAssignment{
				RoleName: agent.Role,
				Domain:   agent.Domain,
			},
		)

		repairs = append(
			repairs,
			"added "+agent.Role+" for "+agent.Domain,
		)

	}

	return repairs
}
