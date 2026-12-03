package blockchain

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

type GovernancePolicy struct {
	AllowedDomains []string
}

func NewGovernancePolicy() *GovernancePolicy {

	return &GovernancePolicy{

		AllowedDomains: []string{

			"FireManagement",
			"MedicalManagement",
			"PoliceManagement",
			"TrafficManagement",
			"EvacuationManagement",
			"ResourceManagement",
			"CommunicationManagement",
		},
	}
}

func (p *GovernancePolicy) ValidateOrganization(
	proposal llm.OrganizationProposal,
) error {

	foundCoordinator := false

	for _, domain := range proposal.RequiredDomains {

		if !p.isAllowedDomain(domain) {

			return fmt.Errorf(
				"domain %s is not authorized",
				domain,
			)

		}

	}

	for _, role := range proposal.RequiredRoles {

		if role.Domain == proposal.CoordinatorDomain {

			foundCoordinator = true

		}

	}

	if !foundCoordinator {

		return fmt.Errorf(
			"coordinator domain has no assigned role",
		)

	}

	if proposal.CoordinatorDomain == "FireManagement" &&
		proposal.Mission == "Detect wildfire and coordinate evacuation." {

		return fmt.Errorf(
			"FireManagement cannot coordinate evacuation",
		)

	}

	return nil

}

func (p *GovernancePolicy) ValidateReorganization(
	intent llm.ReorganizationIntent,
) error {

	if intent.Coordinator == "" {

		return fmt.Errorf(
			"coordinator cannot be empty",
		)

	}

	if !p.isAllowedDomain(intent.Coordinator) {

		return fmt.Errorf(
			"invalid coordinator domain",
		)

	}

	for _, domain := range intent.DeactivateDomains {

		if domain == intent.Coordinator {

			return fmt.Errorf(
				"cannot deactivate coordinator domain",
			)

		}

	}

	return nil

}

func (p *GovernancePolicy) isAllowedDomain(
	domain string,
) bool {

	for _, d := range p.AllowedDomains {

		if d == domain {

			return true

		}

	}

	return false

}
