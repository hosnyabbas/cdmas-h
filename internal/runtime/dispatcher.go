package runtime

import (
	"time"

	"github.com/google/uuid"
)

type Dispatcher struct {
	directory *Directory
}

func NewDispatcher(
	directory *Directory,
) *Dispatcher {

	return &Dispatcher{
		directory: directory,
	}
}

func (d *Dispatcher) Dispatch(
	task Task,
) bool {

	agents :=
		d.directory.FindByDomain(
			task.Domain,
		)

	if len(agents) == 0 {
		return false
	}

	agent := agents[0]

	agent.Mailbox.Push(
		Message{

			ID: uuid.NewString(),

			MissionID: task.MissionID,

			From: "Runtime",

			To: agent.ID,

			Type: CommandMessage,

			Payload: task,

			Time: time.Now(),
		},
	)

	return true
}
