package llm

import (
	"strings"

	"github.com/hosnyabbas/cdmas-h/internal/situation"
)

func BuildSituationPrompt(
	s *situation.Situation,
	availableDomains []string,
	availableRoles []string,
) string {

	var sb strings.Builder

	sb.WriteString(`
You are the Organization Intelligence Engine (OIE) of a
Cross-Domain Hierarchical Multi-Agent System (CDHMAS).

A critical operational situation has been detected.

Your task is to recommend a dynamic cross-domain organization
that can mitigate the situation.

Current Situation:

`)

	sb.WriteString("Type: ")
	sb.WriteString(s.Type)
	sb.WriteString("\n")

	sb.WriteString("Description: ")
	sb.WriteString(s.Description)
	sb.WriteString("\n")

	sb.WriteString("Severity: ")
	sb.WriteString(s.Severity)
	sb.WriteString("\n\n")

	sb.WriteString("Affected Domains:\n")

	for _, d := range s.AffectedDomains {
		sb.WriteString("- ")
		sb.WriteString(d)
		sb.WriteString("\n")
	}

	sb.WriteString(`

Available Domains:

`)

	for _, d := range availableDomains {
		sb.WriteString("- ")
		sb.WriteString(d)
		sb.WriteString("\n")
	}

	sb.WriteString(`

Available Roles:

`)

	for _, r := range availableRoles {
		sb.WriteString("- ")
		sb.WriteString(r)
		sb.WriteString("\n")
	}

	sb.WriteString(`

Generate a dynamic organization proposal.

Return ONLY valid JSON.

Use this schema:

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


Rules:

1. Do not create new domains.
2. Do not create new roles.
3. Use only available domains and roles.
4. Coordinator domain must be one of required_domains.
5. Return JSON only.
6. No explanation.
`)

	return sb.String()
}
