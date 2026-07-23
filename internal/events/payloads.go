package events

// DomainPayload is used for domain activation/deactivation events.
type DomainPayload struct {
	Domain string
}

// AgentPayload is used when an agent is assigned or removed.
type AgentPayload struct {
	AgentID string
	Domain  string
	Role    string
}

// CoordinatorPayload is used when the coordinator changes.
type CoordinatorPayload struct {
	OldCoordinator string
	NewCoordinator string
}

// MissionPayload is emitted when a new mission is received.
type MissionPayload struct {
	Mission  string
	Priority string
}

// OrganizationPayload describes the generated organization.
type OrganizationPayload struct {
	Coordinator string
	Domains     []string
}

// PolicyPayload represents the outcome of policy validation.
type PolicyPayload struct {
	Approved bool
	Reason   string
}
