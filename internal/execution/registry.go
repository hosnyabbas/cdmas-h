package execution

type Registry struct {
	executors map[string]Executor
}

func NewRegistry() *Registry {

	return &Registry{
		executors: make(map[string]Executor),
	}
}

func (r *Registry) Register(
	role string,
	executor Executor,
) {

	r.executors[role] = executor
}

func (r *Registry) Get(
	role string,
) (Executor, bool) {

	executor, ok := r.executors[role]

	return executor, ok
}
