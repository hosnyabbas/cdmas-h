package hierarchy

import (
	"testing"

	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/policy"
)

func TestRealReorganizationEventLifecycle(t *testing.T) {

	h := Hierarchy{
		Mission: "Wildfire evacuation",
		Nodes: []Node{
			{
				Domain: "FireManagement",
			},
			{
				Domain:      "EvacuationManagement",
				Coordinator: true,
			},
		},
	}

	registry := &config.AgentRegistry{}

	bus := events.NewBus()

	eventChannel := bus.Subscribe()

	policies := &policy.Policies{}

	intent := llm.ReorganizationIntent{

		Reason: "Fire extinguished",

		DeactivateDomains: []string{
			"FireManagement",
		},

		Coordinator: "EvacuationManagement",
	}

	err := ApplyReorganization(
		&h,
		intent,
		registry,
		policies,
		bus,
		"test-mission",
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := []events.EventType{

		events.ReorganizationStarted,

		events.DomainDeactivated,

		events.ReorganizationCompleted,
	}

	for _, expectedType := range expected {

		event := <-eventChannel

		if event.Type != expectedType {

			t.Fatalf(
				"expected %s, got %s",
				expectedType,
				event.Type,
			)
		}
	}

	// Verify hierarchy changed

	for _, node := range h.Nodes {

		if node.Domain == "FireManagement" {

			t.Fatal(
				"FireManagement still exists",
			)
		}
	}
}
