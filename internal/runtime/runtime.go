package runtime

import (
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/intelligence"
	"github.com/hosnyabbas/cdmas-h/internal/situation"
)

type Runtime struct {
	EventBus *events.Bus

	Assessor intelligence.Assessor

	Builder *situation.Builder

	State *State

	Dispatcher *Dispatcher
}

func New() *Runtime {

	return &Runtime{

		EventBus: events.NewBus(),

		Assessor: intelligence.NewRuleAssessor(),

		Builder: situation.NewBuilder(),

		State: &State{},
	}
}

func NewWithBus(
	bus *events.Bus,
) *Runtime {

	return &Runtime{

		EventBus: bus,

		Assessor: intelligence.NewRuleAssessor(),

		Builder: situation.NewBuilder(),

		State: &State{},
	}
}

func (r *Runtime) AttachDirectory(
	directory *Directory,
) {

	r.Dispatcher = NewDispatcher(
		directory,
	)
}
