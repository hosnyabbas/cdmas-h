package hierarchy

import "github.com/hosny/CDHMAS/internal/config"

type Node struct {
	Domain      string         `json:"domain"`
	Coordinator bool           `json:"coordinator"`
	Agents      []config.Agent `json:"agents"`
}

type Hierarchy struct {
	Mission string `json:"mission"`
	Nodes   []Node `json:"nodes"`
}
