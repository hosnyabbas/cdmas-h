package events

type AgentCreatedPayload struct {
	AgentID string `json:"agent_id"`

	Name string `json:"name"`

	Domain string `json:"domain"`

	Role string `json:"role"`
}


type AgentStatePayload struct {
	AgentID string `json:"agent_id"`

	Previous string `json:"previous"`

	Current string `json:"current"`
}