package events

import "time"

type EventType string

const (
	// Mission
	MissionReceived EventType = "MissionReceived"

	// Planning
	OrganizationGenerated EventType = "OrganizationGenerated"

	// Hierarchy
	HierarchyCreated EventType = "HierarchyCreated"

	DomainActivated EventType = "DomainActivated"

	DomainDeactivated EventType = "DomainDeactivated"

	CoordinatorChanged EventType = "CoordinatorChanged"

	AgentAssigned EventType = "AgentAssigned"

	AgentRemoved EventType = "AgentRemoved"

	// Reorganization
	ReorganizationStarted EventType = "ReorganizationStarted"

	ReorganizationCompleted EventType = "ReorganizationCompleted"

	// Governance
	PolicyApproved EventType = "PolicyApproved"

	PolicyRejected EventType = "PolicyRejected"

	// Blockchain (future)

	BlockchainApproved EventType = "BlockchainApproved"

	BlockchainRejected EventType = "BlockchainRejected"

	MissionCreated EventType = "MissionCreated"

	MissionCompleted EventType = "MissionCompleted"
)

type Event struct {

	// Unique identifier for this event
	ID string

	// Groups related events belonging to the same
	// organizational change proposal (OCP)
	CorrelationID string

	// Time the event was created
	Time time.Time
	// mission id
	MissionID string
	// Event category
	Type EventType

	// Component that produced the event
	Source string

	// Event-specific data
	Payload any
}
