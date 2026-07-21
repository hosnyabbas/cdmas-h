package validator

import (
	"fmt"
	"strings"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/llm"
)

func ValidateProposal(
	p llm.OrganizationProposal,
	registry *config.DomainRegistry,
) error {

	errs := &ValidationError{}

	if strings.TrimSpace(p.Mission) == "" {
		errs.Add("mission cannot be empty")
	}

	switch strings.ToLower(p.Priority) {
	case "low", "medium", "high", "critical":
	default:
		return fmt.Errorf("invalid priority: %s", p.Priority)
	}

	if len(p.RequiredDomains) == 0 {
		errs.Add("no required domains")
	}

	if p.EstimatedAgents <= 0 {
		errs.Add("estimated_agents must be > 0")
	}

	if strings.TrimSpace(p.CoordinatorDomain) == "" {
		errs.Add("missing coordinator domain")
	}

	if len(p.RequiredRoles) == 0 {
		errs.Add("no required roles")
	}

	// Build a lookup table for domains
	domainMap := make(map[string]bool)

	for _, d := range p.RequiredDomains {
		domainMap[d] = true
	}

	for _, r := range p.RequiredRoles {

		if strings.TrimSpace(r.RoleName) == "" {
			errs.Add("role name missing")
		}

		if !domainMap[r.Domain] {
			errs.Add(fmt.Sprintf(
				"role %s belongs to required domain %s that is missing from required_domains",
				r.RoleName,
				r.Domain,
			))
		}
	}

	if !registry.Exists(p.CoordinatorDomain) {
		return fmt.Errorf(
			"unknown coordinator domain: %s",
			p.CoordinatorDomain)
	}
	for _, domain := range p.RequiredDomains {
		if !registry.Exists(domain) {
			errs.Add(fmt.Sprintf(
				"unknown required domain: %s",
				domain,
			))
		}
	}

	for _, role := range p.RequiredRoles {
		if !registry.Exists(role.Domain) {
			errs.Add(fmt.Sprintf(
				"role %s references unregistered domain %s",
				role.RoleName,
				role.Domain,
			))
		}
	}

	// Coordinator domain must be one of the required domains.
	if !domainMap[p.CoordinatorDomain] {
		errs.Add(fmt.Sprintf(
			"coordinator domain '%s' is not included in required_domains",
			p.CoordinatorDomain,
		))
	}

	if errs.HasErrors() {
		return errs
	}

	return nil
}
