package runtime

import (
	"time"

	"github.com/google/uuid"

	agentpkg "github.com/hosny/CDHMAS/internal/agent"
)

type MailboxAgent interface {
	agentpkg.Agent
	GetMailbox() *Mailbox
}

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

	agents := d.directory.FindByDomain(
		task.Domain,
	)

	if len(agents) == 0 {
		return false
	}

	runtimeAgent, ok := agents[0].(MailboxAgent)

	if !ok {
		return false
	}

	runtimeAgent.GetMailbox().Push(
		Message{
			ID: uuid.NewString(),

			MissionID: task.MissionID,

			From: "Runtime",

			To: runtimeAgent.ID(),

			Type: CommandMessage,

			Payload: task,

			Time: time.Now(),
		},
	)

	return true
}