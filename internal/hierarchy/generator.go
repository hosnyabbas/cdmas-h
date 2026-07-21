package hierarchy

import "github.com/hosny/CDHMAS/internal/llm"

func GenerateHierarchy(proposal llm.OrganizationProposal) *Hierarchy {

	h := &Hierarchy{
		Mission: proposal.Mission,
	}

	for _, domainName := range proposal.RequiredDomains {

		domain := Domain{
			Name: domainName,
		}

		if domainName == proposal.CoordinatorDomain {
			domain.Coordinator = "Coordinator"
		}

		h.Domains = append(h.Domains, domain)
	}

	// Assign roles.
	for _, r := range proposal.RequiredRoles {

		for i := range h.Domains {

			if h.Domains[i].Name == r.Domain {

				role := Role{
					Name:   r.RoleName,
					Domain: r.Domain,
				}

				h.Domains[i].Roles = append(
					h.Domains[i].Roles,
					role,
				)
			}
		}
	}

	return h
}
