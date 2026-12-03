package hierarchy

import (
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/events"
)

func TestDomainDeactivationEvent(t *testing.T) {

	bus := events.NewBus()

	eventChannel := bus.Subscribe()

	bus.Publish(events.Event{
		Type: events.DomainDeactivated,
		Payload: events.DomainPayload{
			Domain: "FireManagement",
		},
	})

	event := <-eventChannel

	if event.Type != events.DomainDeactivated {
		t.Fatal("expected DomainDeactivated event")
	}

	payload, ok := event.Payload.(events.DomainPayload)

	if !ok {
		t.Fatal("invalid event payload")
	}

	if payload.Domain != "FireManagement" {
		t.Fatal("wrong domain in event")
	}
}
