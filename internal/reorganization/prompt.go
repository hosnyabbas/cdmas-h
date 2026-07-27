package reorganization

import (
	"strings"
)

func BuildPrompt(
	availableDomains []string,
	availableRoles []string,
	currentCoordinator string,
	situation string,
) string {

	var sb strings.Builder

	sb.WriteString(`
You are an organizational planner for a Cross-Domain Hierarchical Multi-Agent System.

Return ONLY valid JSON.

Generate a reorganization proposal according to the current situation.

Available domains:
`)

	for _, d := range availableDomains {

		sb.WriteString("- ")
		sb.WriteString(d)
		sb.WriteString("\n")
	}

	sb.WriteString("\nAvailable roles:\n")

	for _, r := range availableRoles {

		sb.WriteString("- ")
		sb.WriteString(r)
		sb.WriteString("\n")
	}

	sb.WriteString("\nCurrent coordinator:\n")
	sb.WriteString(currentCoordinator)

	sb.WriteString(`

Situation:

`)
	sb.WriteString(situation)

	sb.WriteString(`

Return JSON format:

{
 "reason":"",
 "priority":"",
 "activate_domains":[],
 "deactivate_domains":[],
 "required_roles":[
   {
     "role_name":"",
     "domain":""
   }
 ],
 "coordinator":""
}

Rules:

- Use only available domains.
- Every activated domain must have at least one role.
- Role domain must match activated domain.
- Exactly one coordinator must exist.
- Do not invent roles or domains.

`)

	return sb.String()
}
