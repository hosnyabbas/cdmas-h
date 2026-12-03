package runtime

import "github.com/hosnyabbas/cdmas-h/internal/agent"

type Agent struct {
	*agent.BaseAgent
	MissionID string
	Parent    string

	Children []string

	Mailbox *Mailbox

	Knowledge map[string]any

	CurrentTask string
}

func (a *Agent) GetMailbox() *Mailbox {
	return a.Mailbox
}

var _ agent.Agent = (*Agent)(nil)
