package reorganization

import (
	"fmt"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"sync/atomic"
	"testing"
	"time"
)

func testSituationEvent() events.Event {
	return events.NewEvent(
		events.SituationCreated,
		"test-mission",
		"test",
		nil,
	)
}

func TestSubscriberStartIsIdempotent(t *testing.T) {
	bus := events.NewBus()
	handled := make(chan events.Event, 2)

	s := &Subscriber{
		bus: bus,
		handleSituationUpdate: func(e events.Event) error {
			handled <- e
			return nil
		},
	}

	s.Start()
	s.Start()

	if err := bus.Publish(testSituationEvent()); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	select {
	case <-handled:
	case <-time.After(time.Second):
		t.Fatal("subscriber did not handle the event")
	}

	s.Stop()
}

func TestSubscriberStopBeforeStart(t *testing.T) {
	bus := events.NewBus()
	s := &Subscriber{bus: bus}

	s.Stop()
	s.Start()

	if err := bus.Publish(testSituationEvent()); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// No worker should have been started after Stop.
	if s.started {
		t.Fatal("subscriber started after being stopped")
	}
}

func TestSubscriberStopDrainsAcceptedEvents(t *testing.T) {
	bus := events.NewBus()

	entered := make(chan struct{})
	release := make(chan struct{})
	handled := make(chan string, 2)

	var calls atomic.Int32

	s := &Subscriber{
		bus: bus,
		handleSituationUpdate: func(e events.Event) error {
			n := calls.Add(1)
			if n == 1 {
				close(entered)
				<-release
			}
			handled <- e.MissionID
			return nil
		},
	}

	s.Start()

	first := testSituationEvent()
	first.MissionID = "first"
	if err := bus.Publish(first); err != nil {
		t.Fatalf("first Publish failed: %v", err)
	}

	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("first handler did not start")
	}

	second := testSituationEvent()
	second.MissionID = "second"
	if err := bus.Publish(second); err != nil {
		t.Fatalf("second Publish failed: %v", err)
	}

	stopped := make(chan struct{})
	go func() {
		s.Stop()
		close(stopped)
	}()

	select {
	case <-stopped:
		t.Fatal("Stop returned before the active handler completed")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)

	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Stop did not finish after the handler was released")
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 handled events, got %d", got)
	}

	firstHandled := <-handled
	secondHandled := <-handled

	if firstHandled != "first" || secondHandled != "second" {
		t.Fatalf(
			"accepted events were not handled in order: %q, %q",
			firstHandled,
			secondHandled,
		)
	}

	// A publication after Stop must not reach this subscriber.
	after := testSituationEvent()
	after.MissionID = "after-stop"
	if err := bus.Publish(after); err != nil {
		t.Fatalf("post-stop Publish failed: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("post-stop event was handled; total calls = %d", got)
	}

	s.Stop()
}

func TestSubscriberConcurrentPublishAndStop(t *testing.T) {
	bus := events.NewBus()

	var handled atomic.Int32
	s := &Subscriber{
		bus: bus,
		handleSituationUpdate: func(events.Event) error {
			handled.Add(1)
			return nil
		},
	}

	s.Start()

	publisherStarted := make(chan struct{})
	firstPublished := make(chan struct{})
	stopPublishing := make(chan struct{})
	publisherDone := make(chan struct{})

	go func() {
		defer close(publisherDone)
		close(publisherStarted)

		first := true
		for {
			select {
			case <-stopPublishing:
				return
			default:
				// Overflow is possible under sustained publication and is
				// intentionally ignored in this lifecycle/concurrency test.
				_ = bus.Publish(testSituationEvent())
				if first {
					close(firstPublished)
					first = false
				}
			}
		}
	}()

	<-publisherStarted
	select {
	case <-firstPublished:
	case <-time.After(time.Second):
		close(stopPublishing)
		<-publisherDone
		s.Stop()
		t.Fatal("publisher did not publish its first event")
	}

	// Stop runs while the publisher goroutine is still publishing.
	stopDone := make(chan struct{})
	go func() {
		s.Stop()
		close(stopDone)
	}()

	select {
	case <-stopDone:
	case <-time.After(2 * time.Second):
		close(stopPublishing)
		<-publisherDone
		t.Fatal("Stop did not complete while publication was concurrent")
	}

	close(stopPublishing)
	<-publisherDone

	handledAtStop := handled.Load()

	// No event published after Stop may be delivered to this subscriber.
	if err := bus.Publish(testSituationEvent()); err != nil {
		t.Fatalf("post-stop Publish failed: %v", err)
	}
	if got := handled.Load(); got != handledAtStop {
		t.Fatalf("subscriber handled an event after Stop: before=%d after=%d", handledAtStop, got)
	}

	// Stop remains idempotent.
	s.Stop()
}

func TestSubscriberReportsHandlerErrors(t *testing.T) {
	bus := events.NewBus()
	reported := make(chan error, 1)

	s := &Subscriber{
		bus: bus,
		handleSituationUpdate: func(events.Event) error {
			return fmt.Errorf("test handler failure")
		},
		reportError: func(err error) {
			reported <- err
		},
	}

	s.Start()
	defer s.Stop()

	if err := bus.Publish(testSituationEvent()); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	select {
	case err := <-reported:
		if err.Error() != "test handler failure" {
			t.Fatalf("unexpected reported error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler error was not reported")
	}
}
