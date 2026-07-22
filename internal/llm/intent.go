package llm

// ReorganizationIntent represents the LLM's organizational decision.
// It intentionally contains NO agent IDs.
// The Allocation Engine will later resolve roles into agents.

type ReorganizationIntent struct {

	// Why the reorganization is needed.
	Reason string `json:"reason"`

	// low | medium | high | critical
	Priority string `json:"priority"`

	// Domains that should become active.
	ActivateDomains []string `json:"activate_domains"`

	// Domains that may be deactivated.
	DeactivateDomains []string `json:"deactivate_domains"`

	// Organizational roles required.
	RequiredRoles []string `json:"required_roles"`

	// Coordinator domain.
	Coordinator string `json:"coordinator"`
}
