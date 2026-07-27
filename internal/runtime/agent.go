package runtime

type AgentStatus string

const (
	AgentInactive AgentStatus = "Inactive"
	AgentIdle     AgentStatus = "Idle"
	AgentBusy     AgentStatus = "Busy"
	AgentWaiting  AgentStatus = "Waiting"
	AgentRunning  AgentStatus = "Running"
	AgentFailed   AgentStatus = "Failed"
	AgentFinished AgentStatus = "Finished"
)

type Agent struct {
	ID string

	Name string

	Domain string

	Role string

	Parent string

	Children []string

	Status AgentStatus

	Mailbox *Mailbox

	Knowledge map[string]any

	CurrentTask string
}
