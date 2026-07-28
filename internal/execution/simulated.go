package execution

import (
	"time"

	"github.com/hosny/CDHMAS/internal/agent"
)

type SimulatedExecutor struct{}

func (e *SimulatedExecutor) Execute(task agent.Task) error {

	time.Sleep(100 * time.Millisecond)

	return nil
}
