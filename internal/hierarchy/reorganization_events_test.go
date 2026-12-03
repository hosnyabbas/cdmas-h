package hierarchy

import (
	"errors"
	"strings"
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/policy"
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
		events.HierarchyUpdated,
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

func TestApplyReorganizationPropagatesDomainDeactivationPublishFailure(t *testing.T) {
	h := Hierarchy{
		Nodes: []Node{
			{Domain: "FireManagement"},
			{Domain: "EvacuationManagement", Coordinator: true},
		},
	}

	bus := events.NewBus()
	eventChannel := bus.Subscribe()

	// Leave room for ReorganizationStarted, but not DomainDeactivated.
	for i := 0; i < 199; i++ {
		if err := bus.Publish(events.NewEvent(
			events.HierarchyUpdated,
			"filler",
			"test",
			nil,
		)); err != nil {
			t.Fatalf("fill subscriber queue at event %d: %v", i, err)
		}
	}

	intent := llm.ReorganizationIntent{
		DeactivateDomains: []string{"FireManagement"},
		Coordinator:       "EvacuationManagement",
	}

	err := ApplyReorganization(
		&h,
		intent,
		&config.AgentRegistry{},
		&policy.Policies{},
		bus,
		"test-mission",
	)

	if !errors.Is(err, events.ErrSubscriberQueueFull) {
		t.Fatalf("expected subscriber queue overflow, got %v", err)
	}

	if !strings.Contains(err.Error(), "domain deactivated") {
		t.Fatalf("expected domain deactivation context, got %v", err)
	}

	// A failed pre-commit publication must leave the live hierarchy unchanged.
	found := false
	for _, node := range h.Nodes {
		if node.Domain == "FireManagement" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("FireManagement was removed despite pre-commit publication failure")
	}

	// The start event was accepted; the failed deactivation event was not.
	for i := 0; i < 200; i++ {
		<-eventChannel
	}
}

func TestApplyReorganizationPropagatesCompletionPublishFailure(t *testing.T) {
	h := Hierarchy{
		Nodes: []Node{
			{Domain: "FireManagement"},
			{Domain: "EvacuationManagement", Coordinator: true},
		},
	}

	bus := events.NewBus()
	eventChannel := bus.Subscribe()

	// Leave room for the three preceding lifecycle events, but not completion.
	for i := 0; i < 197; i++ {
		if err := bus.Publish(events.NewEvent(
			events.HierarchyUpdated,
			"filler",
			"test",
			nil,
		)); err != nil {
			t.Fatalf("fill subscriber queue at event %d: %v", i, err)
		}
	}

	intent := llm.ReorganizationIntent{
		DeactivateDomains: []string{"FireManagement"},
		Coordinator:       "EvacuationManagement",
	}

	err := ApplyReorganization(
		&h,
		intent,
		&config.AgentRegistry{},
		&policy.Policies{},
		bus,
		"test-mission",
	)

	if !errors.Is(err, events.ErrSubscriberQueueFull) {
		t.Fatalf("expected subscriber queue overflow, got %v", err)
	}

	if !strings.Contains(err.Error(), "reorganization completed") {
		t.Fatalf("expected completion publication context, got %v", err)
	}

	var reorgErr *ReorganizationError
	if !errors.As(err, &reorgErr) {
		t.Fatalf("expected ReorganizationError, got %T", err)
	}
	if !reorgErr.Committed {
		t.Fatal("expected hierarchy changes to be committed")
	}

	for _, node := range h.Nodes {
		if node.Domain == "FireManagement" {
			t.Fatal("FireManagement remains after committed reorganization")
		}
	}

	for i := 0; i < 197; i++ {
		<-eventChannel
	}

	expected := []events.EventType{
		events.ReorganizationStarted,
		events.DomainDeactivated,
		events.HierarchyUpdated,
	}

	for _, expectedType := range expected {
		event := <-eventChannel

		if event.Type != expectedType {
			t.Fatalf("expected %s, got %s", expectedType, event.Type)
		}
	}
}
