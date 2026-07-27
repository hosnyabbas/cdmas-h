package agent

type State string

const (

	Idle State = "IDLE"

	Assigned State = "ASSIGNED"

	Running State = "RUNNING"

	Waiting State = "WAITING"

	Completed State = "COMPLETED"

	Failed State = "FAILED"

)