package execution

import "github.com/hosny/CDHMAS/internal/agent"

type Executor interface {
	Execute(task agent.Task) error
}
