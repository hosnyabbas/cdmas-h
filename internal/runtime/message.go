package runtime

import "time"

type MessageType string

const (
	CommandMessage MessageType = "Command"

	ReportMessage MessageType = "Report"

	RequestMessage MessageType = "Request"

	ResponseMessage MessageType = "Response"

	EventMessage MessageType = "Event"
)

type Message struct {
	ID string

	MissionID string

	From string

	To string

	Type MessageType

	Payload any

	Time time.Time
}
