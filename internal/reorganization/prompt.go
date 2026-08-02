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

IMPORTANT:
Return ONLY JSON matching this exact schema.

activate_domains must be an array of strings:
[
  "MedicalManagement",
  "CommunicationManagement"
]

Do NOT use objects inside activate_domains.

required_roles must contain objects:
[
 {
   "role_name": "...",
   "domain": "..."
 }
]


Rules:

- Use only available domains.
- The coordinator field must be a DOMAIN name, not a role name.
- Example: "EvacuationManagement" is valid.
- Example: "EvacuationCoordinator" is invalid.
- Every activated domain must have at least one role.
- Role domain must match activated domain.
- Exactly one coordinator must exist.
- Do not invent roles or domains.

JSON output constraints:

- Return ONLY the JSON object.
- Do not include explanations before or after JSON.
- Do not add IDs, UUIDs, timestamps, or metadata.
- The coordinator field must contain only a domain name or an empty string.
- Do not append any text after the closing brace }.
- Ensure the JSON is syntactically valid and can be parsed by json.Unmarshal().

`)

	return sb.String()
}
