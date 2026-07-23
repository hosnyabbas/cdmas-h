package events

import (
	"testing"
	"time"
)

func TestPublishSubscribe(t *testing.T) {

	bus := NewBus()

	ch := bus.Subscribe()

	event := Event{
		ID:            "1",
		CorrelationID: "OCP-0001",
		Time:          time.Now(),
		Type:          HierarchyCreated,
		Source:        "planner",
	}

	bus.Publish(event)

	got := <-ch

	if got.CorrelationID != "OCP-0001" {
		t.Fatal("wrong correlation ID")
	}
	if got.Type != HierarchyCreated {
		t.Fatal("wrong event")
	}
}
