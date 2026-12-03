package runtime

import (
	"time"

	"github.com/google/uuid"

	agentpkg "github.com/hosnyabbas/cdmas-h/internal/agent"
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

	for _, candidate := range agents {

		if !hasCapability(candidate, task.Role) {
			continue
		}

		if candidate.State() != agentpkg.Idle {
			continue
		}

		runtimeAgent, ok := candidate.(MailboxAgent)

		if !ok {
			continue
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

	return false
}

func hasCapability(
	a agentpkg.Agent,
	required string,
) bool {

	for _, capability := range a.Capabilities() {

		if capability.Name == required {
			return true
		}
	}

	return false
}
