package execution

import "github.com/hosnyabbas/cdmas-h/internal/agent"

type Executor interface {
	Execute(task agent.Task) error
}
