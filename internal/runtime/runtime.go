package runtime

import (
	"github.com/hosny/CDHMAS/internal/events"
)

type Runtime struct {
	EventBus *events.Bus
}

func New() *Runtime {

	return &Runtime{

		EventBus: events.NewBus(),
	}
}
