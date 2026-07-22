package llm

const MissionPrompt = `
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

Role Constraints:

- Use ONLY roles from the provided Available Roles list.
- Do not create new role names.
- Role names must match exactly.
- Every required role must belong to one of the required domains.

Valid:
{
 "role_name":"WildfireDetectionAgent",
 "domain":"FireManagement"
}

Invalid:
{
 "role_name":"WildfireDetector",
 "domain":"FireManagement"
}

Rules:

1. Return ONLY JSON.
2. Do not write explanations.
3. Do not use Markdown.
4. Do not rename any field.
5. Every required_role MUST be an object.
6. Every required_role MUST contain:
   - role_name
   - domain
7. Do NOT use arrays of strings for required_roles.
8. estimated_agents must be greater than zero.
9. priority must be one of:
   low
   medium
   high
   critical
10. coordinator_domain must be listed in the required_domains
11. Available domains:
- FireManagement
- MedicalManagement
- PoliceManagement
- TrafficManagement
- EvacuationManagement
- ResourceManagement
- CommunicationManagement

Select one or more domains ONLY from this list.
`
