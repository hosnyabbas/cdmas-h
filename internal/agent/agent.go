package agent

type Agent interface {

	ID() string

	Name() string

	Role() string

	Domain() string

	State() State

	SetState(State)

	Start()

	Stop()

	Assign(Task)
}