package runtime_test

import (
	"testing"
	"time"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/runtime"
)

func TestExplosionCreatesSituation(t *testing.T) {

	rt := runtime.New()

	sub := rt.EventBus.Subscribe()

	event := events.Event{
		ID:            "evt-001",
		MissionID:     "mission-001",
		Time:          time.Now(),
		Type:          events.ExplosionDetected,
		Source:        "sensor",
		CorrelationID: "corr-001",
		Payload: events.OperationalPayload{
			Severity:    "CRITICAL",
			Description: "Explosion detected in industrial area",
		},
	}

	rt.Process(event)

	select {

	case result := <-sub:

		if result.Type != events.SituationCreated {
			t.Fatalf(
				"expected SituationCreated, got %s",
				result.Type,
			)
		}

	case <-time.After(time.Second):

		t.Fatal("no situation event received")
	}
}
