package llm

// ReorganizationIntent represents the LLM's organizational decision.
// It intentionally contains NO agent IDs.
// The Allocation Engine will later resolve roles into agents.

type ReorganizationIntent struct {
	Reason string `json:"reason"`

	Priority string `json:"priority"`

	ActivateDomains []string `json:"activate_domains"`

	DeactivateDomains []string `json:"deactivate_domains"`

	RequiredRoles []RoleAssignment `json:"required_roles"`

	Coordinator string `json:"coordinator"`
}
