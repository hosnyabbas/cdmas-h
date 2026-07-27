package hierarchy

import "github.com/hosny/CDHMAS/internal/config"

type AgentNode struct {
    config.Agent

    Parent string

    Children []string

    Level int

    Authority int
}

type Node struct {
    Domain      string

    Coordinator bool

    Agents      []AgentNode
}

type Hierarchy struct {
    Mission string

    RootDomain string

    Nodes []Node
}