package events

import "time"

type EventType string

const (
	MissionReceived EventType = "MissionReceived"

	OrganizationGenerated EventType = "OrganizationGenerated"

	HierarchyCreated EventType = "HierarchyCreated"

	HierarchyUpdated EventType = "HierarchyUpdated"

	DomainActivated EventType = "DomainActivated"

    DomainAlreadyActive EventType = "DomainAlreadyActive"

	DomainDeactivated EventType = "DomainDeactivated"

	CoordinatorChanged EventType = "CoordinatorChanged"

	AgentCreated EventType = "AgentCreated"

	AgentAssigned EventType = "AgentAssigned"

	AgentStateChanged EventType = "AgentStateChanged"

	AgentRemoved EventType = "AgentRemoved"

	AgentStarted EventType = "AgentStarted"

    TaskAssigned EventType = "TaskAssigned"

    AgentCompleted EventType = "AgentCompleted"

	AgentReportGenerated EventType = "AgentReportGenerated"

	ReorganizationStarted EventType = "ReorganizationStarted"

	ReorganizationCompleted EventType = "ReorganizationCompleted"

	ReorganizationRejected EventType = "ReorganizationRejected"

	PolicyApproved EventType = "PolicyApproved"

	PolicyRejected EventType = "PolicyRejected"

	BlockchainApproved EventType = "BlockchainApproved"

	BlockchainRejected EventType = "BlockchainRejected"

	BlockchainTransactionCreated EventType = "BlockchainTransactionCreated"

	GovernanceDecisionCommitted EventType = "GovernanceDecisionCommitted"

	MissionCreated EventType = "MissionCreated"

	MissionCompleted EventType = "MissionCompleted"

	// Situation lifecycle events.
	SituationCreated EventType = "SituationCreated"

	SituationUpdated EventType = "SituationUpdated"

	SituationResolved EventType = "SituationResolved"
	// -----------------------------------------------------------------------------
	// Operational Events (Environment)
	// -----------------------------------------------------------------------------

	ExplosionDetected EventType = "ExplosionDetected"

	FireDetected EventType = "FireDetected"

	FloodDetected EventType = "FloodDetected"

	PowerOutageDetected EventType = "PowerOutageDetected"

	WaterLeakDetected EventType = "WaterLeakDetected"

	CyberAttackDetected EventType = "CyberAttackDetected"

	RoadBlocked EventType = "RoadBlocked"

	TrafficCongestionDetected EventType = "TrafficCongestionDetected"

	HospitalOverloaded EventType = "HospitalOverloaded"

	ResourceShortage EventType = "ResourceShortage"

	OrganizationProposalGenerated EventType = "OrganizationProposalGenerated"
)

type Event struct {
	ID string `json:"id"`

	Sequence uint64 `json:"sequence"`

	CorrelationID string `json:"correlation_id"`

	Time time.Time `json:"time"`

	MissionID string `json:"mission_id"`

	Type EventType `json:"type"`

	Source string `json:"source"`

	Payload any `json:"payload"`
}
