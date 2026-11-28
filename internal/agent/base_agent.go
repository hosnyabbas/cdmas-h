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
	quit  chan struct{}
	done  chan struct{}

	mutex       sync.RWMutex
	lifecycleMu sync.Mutex
	started     bool
	stopped     bool
	doneOnce    sync.Once
	assignments sync.WaitGroup
}

func NewBaseAgent(id, name, role, domain string) *BaseAgent {
	return &BaseAgent{
		id:     id,
		name:   name,
		role:   role,
		domain: domain,
		capabilities: []Capability{
			{Name: role},
		},
		state: Idle,
		tasks: make(chan Task, 10),
		quit:  make(chan struct{}),
		done:  make(chan struct{}),
	}
}

func (a *BaseAgent) ID() string     { return a.id }
func (a *BaseAgent) Name() string   { return a.name }
func (a *BaseAgent) Role() string   { return a.role }
func (a *BaseAgent) Domain() string { return a.domain }

func (a *BaseAgent) Assign(task Task) {
	a.lifecycleMu.Lock()
	if a.stopped {
		a.lifecycleMu.Unlock()
		return
	}
	a.assignments.Add(1)
	a.lifecycleMu.Unlock()

	defer a.assignments.Done()

	select {
	case a.tasks <- task:
	case <-a.quit:
	}
}

func (a *BaseAgent) Start() {
	a.lifecycleMu.Lock()
	defer a.lifecycleMu.Unlock()

	if a.started || a.stopped {
		return
	}

	a.started = true
	go a.run()
}

func (a *BaseAgent) run() {
	defer a.doneOnce.Do(func() { close(a.done) })

	for {
		select {
		case task := <-a.tasks:
			a.execute(task)

		case <-a.quit:
			// Wait until all assignments that began before shutdown
			// have either been accepted or abandoned.
			a.assignments.Wait()

			// Drain tasks accepted before shutdown.
			for {
				select {
				case task := <-a.tasks:
					a.execute(task)
				default:
					return
				}
			}
		}
	}
}

func (a *BaseAgent) Stop() {
	a.lifecycleMu.Lock()

	if !a.stopped {
		a.stopped = true

		// If Start was never called, launch the worker so it can
		// drain tasks accepted before shutdown.
		if !a.started {
			a.started = true
			go a.run()
		}

		close(a.quit)
	}

	done := a.done
	a.lifecycleMu.Unlock()

	<-done
}

func (a *BaseAgent) execute(task Task) {
	a.mutex.Lock()
	a.state = Running
	a.mutex.Unlock()

	fmt.Printf("%s executing task %s\n", a.name, task.Name)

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
	return append([]Capability(nil), a.capabilities...)
}
