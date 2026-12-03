package hierarchy

import "github.com/hosnyabbas/cdmas-h/internal/config"

type AgentNode struct {
	config.Agent

	Parent string `json:"parent"`

	Children []string `json:"children"`

	Level int `json:"level"`

	Authority int `json:"authority"`
}

type Node struct {
	Domain string `json:"domain"`

	Coordinator bool `json:"coordinator"`

	Agents []AgentNode `json:"agents"`
}

type Hierarchy struct {
	Mission string `json:"mission"`

	RootDomain string `json:"rootDomain"`

	Nodes []Node `json:"nodes"`
}
