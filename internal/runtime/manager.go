package runtime

import (
	"github.com/hosny/CDHMAS/internal/hierarchy"
)

type Manager struct {
	Hierarchy *hierarchy.Hierarchy
	directory *Directory
}

func NewManager() *Manager {
	return &Manager{
		directory: NewDirectory(),
	}
}

func (m *Manager) Build(
	h *hierarchy.Hierarchy,
) error {

	for _, node := range h.Nodes {

		for _, cfg := range node.Agents {

			agent := &Agent{

				ID: cfg.ID,

				Name: cfg.Name,

				Domain: node.Domain,

				Role: cfg.Role,

				Status: AgentIdle,

				Mailbox: NewMailbox(),

				Knowledge: make(map[string]any),
			}

			m.directory.Register(agent)
		}
	}

	return nil
}