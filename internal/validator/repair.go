package validator

import (
	"strings"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func RepairProposal(p *llm.OrganizationProposal) []string {

	var repairs []string

	// Remove duplicate domains.
	seen := make(map[string]bool)

	var domains []string

	for _, d := range p.RequiredDomains {

		d = strings.TrimSpace(d)

		if d == "" {
			continue
		}

		if !seen[d] {

			seen[d] = true

			domains = append(domains, d)
		}
	}

	p.RequiredDomains = domains

	// Ensure coordinator domain exists.
	if strings.TrimSpace(p.CoordinatorDomain) != "" {

		if !seen[p.CoordinatorDomain] {

			p.RequiredDomains =
				append(
					p.RequiredDomains,
					p.CoordinatorDomain,
				)

			seen[p.CoordinatorDomain] = true

			repairs = append(
				repairs,
				"added coordinator domain to required_domains",
			)
		}
	}

	// Ensure every role domain exists.
	for _, role := range p.RequiredRoles {

		domain := strings.TrimSpace(role.Domain)

		if domain == "" {
			continue
		}

		if !seen[domain] {

			p.RequiredDomains =
				append(
					p.RequiredDomains,
					domain,
				)

			seen[domain] = true

			repairs = append(
				repairs,
				"added missing required domain "+domain,
			)
		}
	}

	return repairs
}
