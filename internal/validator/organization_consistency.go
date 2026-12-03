package validator

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

// ------------------------------------------------------------
// Shared implementation
// ------------------------------------------------------------

func validateRequiredRoles(
	h hierarchy.Hierarchy,
	requiredRoles []llm.RoleAssignment,
	context string,
) error {

	errs := &ValidationError{}

	//----------------------------------------------------
	// Build lookup:
	// domain -> role -> exists
	//----------------------------------------------------

	available := make(map[string]map[string]bool)

	for _, node := range h.Nodes {

		if _, ok := available[node.Domain]; !ok {
			available[node.Domain] = make(map[string]bool)
		}

		for _, agent := range node.Agents {

			available[node.Domain][agent.Role] = true
		}
	}

	//----------------------------------------------------
	// Validate every requested role
	//----------------------------------------------------

	for _, required := range requiredRoles {

		roles, ok := available[required.Domain]

		if !ok {

			errs.Add(fmt.Sprintf(
				"%s: domain %s is missing",
				context,
				required.Domain,
			))

			continue
		}

		if !roles[required.RoleName] {

			errs.Add(fmt.Sprintf(
				"%s: role %s not found in domain %s",
				context,
				required.RoleName,
				required.Domain,
			))
		}
	}

	if errs.HasErrors() {
		return errs
	}

	return nil
}

// ------------------------------------------------------------
// Initial organization
// ------------------------------------------------------------

func ValidateOrganizationConsistency(
	h hierarchy.Hierarchy,
	proposal llm.OrganizationProposal,
) error {

	return validateRequiredRoles(
		h,
		proposal.RequiredRoles,
		"organization",
	)
}

// ------------------------------------------------------------
// Reorganization
// ------------------------------------------------------------

func ValidateReorganizationConsistency(
	h hierarchy.Hierarchy,
	intent llm.ReorganizationIntent,
) error {

	return validateRequiredRoles(
		h,
		intent.RequiredRoles,
		"reorganization",
	)
}
