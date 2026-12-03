package runtime

import (
	"github.com/hosnyabbas/cdmas-h/internal/agent"
)

type Directory struct {
	agents map[string]agent.Agent
}

func NewDirectory() *Directory {

	return &Directory{
		agents: make(map[string]agent.Agent),
	}
}

func (d *Directory) Register(a agent.Agent) {

	d.agents[a.ID()] = a
}

func (d *Directory) Get(id string) (agent.Agent, bool) {

	a, ok := d.agents[id]

	return a, ok
}

func (d *Directory) Remove(id string) {

	delete(d.agents, id)
}

func (d *Directory) Count() int {

	return len(d.agents)
}

func (d *Directory) FindByDomain(domain string) []agent.Agent {

	result := make([]agent.Agent, 0)

	for _, a := range d.agents {

		if a.Domain() == domain {

			result = append(result, a)
		}
	}

	return result
}
