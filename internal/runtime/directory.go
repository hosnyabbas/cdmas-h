package runtime

type Directory struct {
	agents map[string]*Agent
}

func NewDirectory() *Directory {

	return &Directory{
		agents: make(map[string]*Agent),
	}
}

func (d *Directory) Register(agent *Agent) {

	d.agents[agent.ID] = agent
}

func (d *Directory) Get(id string) (*Agent, bool) {

	agent, ok := d.agents[id]

	return agent, ok
}

func (d *Directory) Remove(id string) {

	delete(d.agents, id)
}

func (d *Directory) Count() int {

	return len(d.agents)
}

func (d *Directory) FindByDomain(domain string) []*Agent {

	agents := make([]*Agent, 0)

	for _, agent := range d.agents {

		if agent.Domain == domain {

			agents = append(
				agents,
				agent,
			)
		}
	}

	return agents
}
