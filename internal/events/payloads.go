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

// -----------------------------------------------------------------------------
// Operational Event Payloads
// -----------------------------------------------------------------------------

// Location identifies where an operational event occurred.
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name"`
}

// OperationalPayload is attached to environment events.
type OperationalPayload struct {
	Severity    string   `json:"severity"`
	Description string   `json:"description"`
	Location    Location `json:"location"`
}

// SituationPayload describes a generated CDHMAS situation.
type SituationPayload struct {
	SituationID string `json:"situation_id"`

	MissionID string `json:"mission_id"`

	Type string `json:"type"`

	Severity string `json:"severity"`

	AffectedDomains []string `json:"affected_domains"`

	Description string `json:"description"`

	Status string `json:"status"`
}

// OrganizationProposalPayload contains the LLM-generated proposal.
type OrganizationProposalPayload struct {
	MissionID string `json:"mission_id"`

	SituationID string `json:"situation_id"`

	Proposal string `json:"proposal"`
}

// HierarchyPayload represents a created or updated hierarchy.
type HierarchyPayload struct {

        Mission string `json:"mission"`

        Domains []string `json:"domains"`

}

type AgentReportPayload struct {

    AgentID string `json:"agent_id"`

    Domain string `json:"domain"`

    Role string `json:"role"`

    Task string `json:"task"`

    Result string `json:"result"`

}