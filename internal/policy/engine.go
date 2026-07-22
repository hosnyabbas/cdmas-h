package policy

type Engine struct {
	policies *Policies
}

func NewEngine(p *Policies) *Engine {
	return &Engine{
		policies: p,
	}
}
