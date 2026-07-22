package config

import "fmt"

type AgentRegistry struct {
	agents map[string]Agent
}

// Create a new Agent Registry
func NewAgentRegistry(cfg *AgentsConfig) *AgentRegistry {

	registry := &AgentRegistry{
		agents: make(map[string]Agent),
	}

	for _, agent := range cfg.Agents {
		registry.agents[agent.ID] = agent
	}

	return registry
}

// Check if agent exists
func (r *AgentRegistry) Exists(id string) bool {

	_, ok := r.agents[id]

	return ok
}

// Get agent by ID
func (r *AgentRegistry) Get(id string) (Agent, error) {

	agent, ok := r.agents[id]

	if !ok {
		return Agent{}, fmt.Errorf(
			"agent %s not found",
			id,
		)
	}

	return agent, nil
}

// Return all agents
func (r *AgentRegistry) All() []Agent {

	result := make([]Agent, 0)

	for _, agent := range r.agents {
		result = append(result, agent)
	}

	return result
}

// Find agents belonging to a domain
func (r *AgentRegistry) FindByDomain(domain string) []Agent {

	result := make([]Agent, 0)

	for _, agent := range r.agents {

		if agent.Domain == domain {
			result = append(result, agent)
		}
	}

	return result
}

// Find agents implementing a role
func (r *AgentRegistry) FindByRole(role string) []Agent {

	result := make([]Agent, 0)

	for _, agent := range r.agents {

		if agent.Role == role {
			result = append(result, agent)
		}
	}

	return result
}

// Find agents with a capability
func (r *AgentRegistry) FindByCapability(capability string) []Agent {

	result := make([]Agent, 0)

	for _, agent := range r.agents {

		for _, c := range agent.Capabilities {

			if c == capability {
				result = append(result, agent)
			}
		}
	}

	return result
}
func (r *AgentRegistry) Roles() []string {

	roles := make([]string, 0)

	for _, agent := range r.agents {
		roles = append(
			roles,
			agent.Role,
		)
	}

	return roles
}

// RoleExists returns true if at least one agent implements the role.
func (r *AgentRegistry) RoleExists(role string) bool {

	return len(r.FindByRole(role)) > 0
}
