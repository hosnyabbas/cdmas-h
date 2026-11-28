package events

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestPublishSubscribe(t *testing.T) {
	bus := NewBus()
	sub := bus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	event := Event{
		ID:            "1",
		CorrelationID: "OCP-0001",
		Time:          time.Now(),
		Type:          HierarchyCreated,
		Source:        "planner",
	}

	if err := bus.Publish(event); err != nil {
		t.Fatalf("Publish returned unexpected error: %v", err)
	}

	got := <-sub.C()

	if got.CorrelationID != "OCP-0001" {
		t.Fatalf("wrong correlation ID: %s", got.CorrelationID)
	}
	if got.Type != HierarchyCreated {
		t.Fatalf("wrong event type: %s", got.Type)
	}
	if got.Sequence != 1 {
		t.Fatalf("wrong sequence: got %d, want 1", got.Sequence)
	}
}

func TestPublishReportsOverflowAndContinues(t *testing.T) {
	bus := NewBus()

	slow := bus.SubscribeWithCancel()
	defer slow.Unsubscribe()

	healthy := bus.SubscribeWithCancel()
	defer healthy.Unsubscribe()

	// Fill both subscriber queues.
	for i := 0; i < subscriberQueueCapacity; i++ {
		if err := bus.Publish(Event{Type: SituationUpdated}); err != nil {
			t.Fatalf("unexpected error while filling queue at %d: %v", i, err)
		}
	}

	// Drain only the healthy subscriber. The slow subscriber remains full.
	for i := 0; i < subscriberQueueCapacity; i++ {
		select {
		case <-healthy.C():
		default:
			t.Fatalf("healthy subscriber queue unexpectedly empty at %d", i)
		}
	}

	// The slow subscriber is full, but the healthy subscriber must still
	// receive this event.
	err := bus.Publish(Event{
		Type:      ReorganizationCompleted,
		MissionID: "mission-overflow-test",
	})

	if !errors.Is(err, ErrSubscriberQueueFull) {
		t.Fatalf("expected ErrSubscriberQueueFull, got %v", err)
	}

	got := <-healthy.C()

	if got.Type != ReorganizationCompleted {
		t.Fatalf("healthy subscriber received %s, want %s",
			got.Type, ReorganizationCompleted)
	}

	if got.Sequence != subscriberQueueCapacity+1 {
		t.Fatalf("wrong sequence: got %d, want %d",
			got.Sequence, subscriberQueueCapacity+1)
	}
}

func TestUnsubscribeStopsFutureDeliveryAndPreservesAcceptedEvents(t *testing.T) {
	bus := NewBus()
	sub := bus.SubscribeWithCancel()

	if err := bus.Publish(Event{ID: "accepted", Type: SituationCreated}); err != nil {
		t.Fatalf("unexpected publish error: %v", err)
	}

	sub.UnsubscribeAndWait()
	sub.UnsubscribeAndWait() // Must be idempotent.

	if err := bus.Publish(Event{ID: "after-unsubscribe", Type: SituationUpdated}); err != nil {
		t.Fatalf("unexpected publish error after unsubscribe: %v", err)
	}

	// The previously accepted event remains available.
	got := <-sub.C()
	if got.ID != "accepted" {
		t.Fatalf("got event %q, want previously accepted event", got.ID)
	}

	// No event may be accepted after UnsubscribeAndWait returns.
	select {
	case got := <-sub.C():
		t.Fatalf("received event after unsubscription: %+v", got)
	default:
	}
}

func TestConcurrentPublishPreservesSequence(t *testing.T) {
	bus := NewBus()
	sub := bus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	const publishers = 10
	const eventsPerPublisher = 10
	const total = publishers * eventsPerPublisher

	var wg sync.WaitGroup

	for p := 0; p < publishers; p++ {
		wg.Add(1)

		go func(publisher int) {
			defer wg.Done()

			for i := 0; i < eventsPerPublisher; i++ {
				err := bus.Publish(Event{
					Type:   AgentStateChanged,
					Source: "publisher-test",
				})
				if err != nil {
					t.Errorf("Publish failed: %v", err)
				}
			}
		}(p)
	}

	wg.Wait()

	for expected := uint64(1); expected <= total; expected++ {
		select {
		case got := <-sub.C():
			if got.Sequence != expected {
				t.Fatalf("sequence out of order: got %d, want %d",
					got.Sequence, expected)
			}
		default:
			t.Fatalf("missing event with expected sequence %d", expected)
		}
	}
}

func TestConcurrentPublishAndUnsubscribe(t *testing.T) {
	bus := NewBus()
	sub := bus.SubscribeWithCancel()

	var wg sync.WaitGroup

	for p := 0; p < 4; p++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for i := 0; i < 25; i++ {
				_ = bus.Publish(Event{Type: SituationUpdated})
			}
		}()
	}

	// Competes with publication. The bus must not panic or race.
	sub.UnsubscribeAndWait()

	wg.Wait()

	// Repeated cleanup remains safe.
	sub.Unsubscribe()
}
