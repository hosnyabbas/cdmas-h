package runtime_test

import (
	"errors"
	"testing"
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/runtime"
)

func explosionEvent(id string) events.Event {
	return events.Event{
		ID:            id,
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
}

func fillSubscriptionQueue(t *testing.T, bus *events.Bus) {
	t.Helper()

	sub := bus.SubscribeWithCancel()
	t.Cleanup(sub.Unsubscribe)

	for i := 0; i < 1000; i++ {
		err := bus.Publish(events.Event{
			Type: events.SituationUpdated,
		})

		if errors.Is(err, events.ErrSubscriberQueueFull) {
			return
		}

		if err != nil {
			t.Fatalf("unexpected error while filling subscriber queue: %v", err)
		}
	}

	t.Fatal("subscriber queue did not become full")
}

func TestExplosionCreatesSituation(t *testing.T) {
	rt := runtime.New()
	sub := rt.EventBus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	if err := rt.Process(explosionEvent("evt-001")); err != nil {
		t.Fatalf("Process() failed: %v", err)
	}

	if rt.State.CurrentSituation == nil {
		t.Fatal("expected a situation to be created")
	}

	select {
	case result := <-sub.C():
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

func TestProcessUpdatesExistingSituation(t *testing.T) {
	rt := runtime.New()

	if err := rt.Process(explosionEvent("evt-001")); err != nil {
		t.Fatalf("initial Process() failed: %v", err)
	}

	sub := rt.EventBus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	if err := rt.Process(explosionEvent("evt-002")); err != nil {
		t.Fatalf("update Process() failed: %v", err)
	}

	if got := len(rt.State.CurrentSituation.TriggerEvents); got != 2 {
		t.Fatalf("expected 2 trigger events, got %d", got)
	}

	select {
	case result := <-sub.C():
		if result.Type != events.SituationUpdated {
			t.Fatalf(
				"expected SituationUpdated, got %s",
				result.Type,
			)
		}

	case <-time.After(time.Second):
		t.Fatal("no situation update event received")
	}
}

func TestProcessReturnsCreatePublicationError(t *testing.T) {
	rt := runtime.New()
	fillSubscriptionQueue(t, rt.EventBus)

	err := rt.Process(explosionEvent("evt-create-overflow"))

	if !errors.Is(err, events.ErrSubscriberQueueFull) {
		t.Fatalf(
			"expected subscriber queue overflow error, got %v",
			err,
		)
	}

	// Publication failure does not roll back the created situation.
	if rt.State.CurrentSituation == nil {
		t.Fatal("expected situation state to remain created after publication failure")
	}

	if rt.State.ActiveMissionID != "mission-001" {
		t.Fatalf(
			"expected active mission mission-001, got %q",
			rt.State.ActiveMissionID,
		)
	}
}

func TestProcessReturnsUpdatePublicationError(t *testing.T) {
	rt := runtime.New()

	if err := rt.Process(explosionEvent("evt-initial")); err != nil {
		t.Fatalf("initial Process() failed: %v", err)
	}

	fillSubscriptionQueue(t, rt.EventBus)

	err := rt.Process(explosionEvent("evt-update-overflow"))

	if !errors.Is(err, events.ErrSubscriberQueueFull) {
		t.Fatalf(
			"expected subscriber queue overflow error, got %v",
			err,
		)
	}

	// The update is retained even though its notification was not delivered.
	if got := len(rt.State.CurrentSituation.TriggerEvents); got != 2 {
		t.Fatalf(
			"expected 2 trigger events after publication failure, got %d",
			got,
		)
	}
}

func TestProcessRejectsNilBusBeforeCreatingSituation(t *testing.T) {
	rt := runtime.NewWithBus(nil)

	err := rt.Process(explosionEvent("evt-nil-bus"))

	if err == nil {
		t.Fatal("expected an error when processing an escalation without an event bus")
	}

	if rt.State.CurrentSituation != nil {
		t.Fatal("situation should not be created when the event bus is nil")
	}
}

func TestProcessRejectsNilBusBeforeUpdatingSituation(t *testing.T) {
	rt := runtime.New()

	if err := rt.Process(explosionEvent("evt-initial")); err != nil {
		t.Fatalf("initial Process() failed: %v", err)
	}

	rt.EventBus = nil

	err := rt.Process(explosionEvent("evt-nil-bus-update"))

	if err == nil {
		t.Fatal("expected an error when updating a situation without an event bus")
	}

	if got := len(rt.State.CurrentSituation.TriggerEvents); got != 1 {
		t.Fatalf(
			"expected existing situation to remain unchanged, got %d trigger events",
			got,
		)
	}
}
