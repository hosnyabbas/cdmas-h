package execution

import (
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/agent"
)

type SimulatedExecutor struct{}

func (e *SimulatedExecutor) Execute(task agent.Task) error {

	time.Sleep(100 * time.Millisecond)

	return nil
}
