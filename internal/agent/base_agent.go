package agent

import (
	"fmt"
	"sync"
)

type BaseAgent struct {
	id           string
	name         string
	role         string
	domain       string
	capabilities []Capability
	state        State

	tasks chan Task

	quit chan struct{}

	mutex sync.RWMutex
}

func NewBaseAgent(
	id,
	name,
	role,
	domain string,
) *BaseAgent {

	return &BaseAgent{
		id:     id,
		name:   name,
		role:   role,
		domain: domain,
		capabilities: []Capability{
			{
				Name: role,
			},
		},
		state: Idle,

		tasks: make(chan Task, 10),

		quit: make(chan struct{}),
	}
}

func (a *BaseAgent) ID() string {
	return a.id
}

func (a *BaseAgent) Name() string {
	return a.name
}

func (a *BaseAgent) Role() string {
	return a.role
}

func (a *BaseAgent) Domain() string {
	return a.domain
}

func (a *BaseAgent) Assign(
	task Task,
) {
	a.tasks <- task
}

func (a *BaseAgent) Start() {

	go func() {

		for {

			select {

			case task := <-a.tasks:

				a.execute(task)

			case <-a.quit:

				return
			}
		}
	}()
}

func (a *BaseAgent) Stop() {

	close(a.quit)

}

func (a *BaseAgent) execute(
	task Task,
) {

	a.mutex.Lock()
	a.state = Running
	a.mutex.Unlock()

	fmt.Printf(
		"%s executing task %s\n",
		a.name,
		task.Name,
	)

	a.mutex.Lock()
	a.state = Completed
	a.mutex.Unlock()
}
func (a *BaseAgent) State() State {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	return a.state
}

func (a *BaseAgent) SetState(state State) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.state = state
}

func (a *BaseAgent) Capabilities() []Capability {

	a.mutex.RLock()
	defer a.mutex.RUnlock()

	return a.capabilities
}
