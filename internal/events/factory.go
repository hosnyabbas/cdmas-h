package events

import (
	"time"

	"github.com/google/uuid"
)

func NewEvent(
	eventType EventType,
	missionID string,
	source string,
	payload any,
) Event {

	return Event{
		ID:            uuid.New().String(),
		CorrelationID: uuid.New().String(),
		Time:          time.Now().UTC(),
		MissionID:     missionID,
		Type:          eventType,
		Source:        source,
		Payload:       payload,
	}
}

func NewEventWithCorrelation(
	eventType EventType,
	missionID string,
	source string,
	correlationID string,
	payload any,
) Event {

	return Event{
		ID:            uuid.New().String(),
		CorrelationID: correlationID,
		Time:          time.Now().UTC(),
		MissionID:     missionID,
		Type:          eventType,
		Source:        source,
		Payload:       payload,
	}
}
