package llm_test

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

func TestParseOrganizationProposal(t *testing.T) {

	response := `
{
 "mission":"Explosion response",
 "priority":"critical",
 "required_domains":[
   "EnergyManagement"
 ],
 "coordinator_domain":"EnergyManagement",
 "required_roles":[
   {
     "role_name":"CoordinatorAgent",
     "domain":"EnergyManagement"
   }
 ],
 "estimated_agents":3
}
`

	proposal, err :=
		llm.ParseOrganizationProposal(response)

	if err != nil {

		t.Fatal(err)
	}

	if proposal.CoordinatorDomain != "EnergyManagement" {

		t.Fatalf(
			"unexpected coordinator %s",
			proposal.CoordinatorDomain,
		)
	}

	if proposal.EstimatedAgents != 3 {

		t.Fatalf(
			"unexpected agent count",
		)
	}
}
