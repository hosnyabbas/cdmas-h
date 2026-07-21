package hierarchy

import "github.com/hosny/CDHMAS/internal/config"

type Node struct {
	Domain      string
	Coordinator bool
	Agents      []config.Agent
}

type Hierarchy struct {
	Mission string
	Nodes   []Node
}
