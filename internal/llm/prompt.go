package llm

import (
	"strings"
)

func BuildMissionPrompt(
	availableDomains []string,
	availableRoles []string,
) string {

	var sb strings.Builder

	sb.WriteString(`
You are the Organization Intelligence Engine (OIE) of a
Cross-Domain Hierarchical Multi-Agent System (CDHMAS).

Analyze the mission and generate an organization proposal.

Mission:
Detect wildfire and coordinate evacuation.

Return ONLY valid JSON.

Use EXACTLY the following schema:

{
  "mission": "string",
  "priority": "low | medium | high | critical",
  "required_domains": [
    "string"
  ],
  "coordinator_domain": "string",
  "required_roles": [
    {
      "role_name": "string",
      "domain": "string"
    }
  ],
  "estimated_agents": integer
}


Available Domains:

`)

	for _, d := range availableDomains {
		sb.WriteString("- ")
		sb.WriteString(d)
		sb.WriteString("\n")
	}

	sb.WriteString(`

Available Roles (ENUM):

`)

	for _, r := range availableRoles {
		sb.WriteString("- ")
		sb.WriteString(r)
		sb.WriteString("\n")
	}

	sb.WriteString(`

ROLE ENUMERATION RULE (MANDATORY):

role_name is an ENUM value.

You MUST copy role_name EXACTLY from Available Roles.

Allowed example:

{
 "role_name":"WildfireDetectionAgent",
 "domain":"FireManagement"
}


Forbidden examples:

{
 "role_name":"WildfireDetector",
 "domain":"FireManagement"
}

{
 "role_name":"EmergencyCoordinatingOfficer",
 "domain":"EvacuationManagement"
}


Do NOT create new roles.

If a capability is needed but no exact role exists:
select the closest available existing role.

Role Constraints:

- Every required role must exist in Available Roles.
- Every required role must belong to one of required_domains.
- Every selected role must correspond to an existing agent.
- Do not rename roles.
- Do not abbreviate roles.


Rules:

1. Return ONLY JSON.
2. Do not write explanations.
3. Do not use Markdown.
4. Do not rename fields.
5. required_roles must contain objects.
6. estimated_agents must be greater than zero.
7. coordinator_domain must be included in required_domains.

`)

	return sb.String()
}
