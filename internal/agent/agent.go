package agent

type Agent interface {
	ID() string

	Name() string

	Role() string

	Domain() string

	State() State

	SetState(State)
	Capabilities() []Capability
	Start()

	Stop()

	Assign(Task)
}
