package events

import (
	"strings"
	"testing"
)

func TestOutcomeRegistryRejectsRecordAfterForget(t *testing.T) {
	registry := NewOutcomeRegistry()

	outcome := TerminalOutcome{
		MissionID: "EXP-RETIRED",
		Type:      ReorganizationCompleted,
	}

	if err := registry.Record(outcome); err != nil {
		t.Fatalf("initial Record() failed: %v", err)
	}

	registry.Forget(outcome.MissionID)

	err := registry.Record(outcome)
	if err == nil {
		t.Fatal("expected Record() to reject a retired mission")
	}

	if !strings.Contains(err.Error(), "retired") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOutcomeRegistryDoesNotWatchRetiredMission(t *testing.T) {
	registry := NewOutcomeRegistry()
	missionID := "EXP-RETIRED-WATCH"

	registry.Forget(missionID)

	ch, cancel := registry.Watch(missionID)
	defer cancel()

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("retired mission watcher unexpectedly received an outcome")
		}
	default:
		t.Fatal("expected watcher channel for retired mission to be closed")
	}
}

func TestOutcomeRegistryForgetRemovesRecordedOutcome(t *testing.T) {
	registry := NewOutcomeRegistry()
	missionID := "EXP-FORGET"

	if err := registry.Record(TerminalOutcome{
		MissionID: missionID,
		Type:      ReorganizationRejected,
		Reason:    "test rejection",
	}); err != nil {
		t.Fatalf("Record() failed: %v", err)
	}

	registry.Forget(missionID)

	ch, cancel := registry.Watch(missionID)
	defer cancel()

	select {
	case outcome, ok := <-ch:
		if ok {
			t.Fatalf("received stale outcome after Forget: %+v", outcome)
		}
	default:
		t.Fatal("expected a closed watcher channel after Forget")
	}
}

func TestOutcomeRegistryForgetClosesActiveWatchers(t *testing.T) {
	registry := NewOutcomeRegistry()
	missionID := "EXP-ACTIVE-WATCHER"

	ch, cancel := registry.Watch(missionID)
	defer cancel()

	registry.Forget(missionID)

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("active watcher received an outcome after Forget")
		}
	default:
		t.Fatal("expected Forget to close the active watcher channel")
	}
}
