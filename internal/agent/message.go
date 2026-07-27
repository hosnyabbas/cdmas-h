package agent

type Message struct {

	From string

	To string

	Type string

	TaskID string

	Payload any

}