package blockchain

import "time"

type Transaction struct {
	ID string `json:"id"`

	Type string `json:"type"`

	MissionID string `json:"mission_id"`

	Timestamp time.Time `json:"timestamp"`

	Actor string `json:"actor"`

	Action string `json:"action"`

	Payload any `json:"payload"`

	Status string `json:"status"`
}
