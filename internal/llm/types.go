package llm

type RoleAssignment struct {
	RoleName string `json:"role_name"`
	Domain   string `json:"domain"`
}

type OrganizationProposal struct {
	Mission           string           `json:"mission"`
	Priority          string           `json:"priority"`
	RequiredDomains   []string         `json:"required_domains"`
	CoordinatorDomain string           `json:"coordinator_domain"`
	RequiredRoles     []RoleAssignment `json:"required_roles"`
	EstimatedAgents   int              `json:"estimated_agents"`
}
