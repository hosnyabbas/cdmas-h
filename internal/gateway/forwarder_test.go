package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/events/client"
)

func newForwarderTestEvent(id string) events.Event {
	return events.Event{
		ID:      id,
		Time:    time.Now(),
		Type:    events.AgentStateChanged,
		Source:  "forwarder-test",
		Payload: map[string]string{"test_id": id},
	}
}

func TestForwarderStopDrainsAcceptedEvents(t *testing.T) {
	bus := events.NewBus()

	firstRequestStarted := make(chan struct{})
	releaseFirstRequest := make(chan struct{})
	received := make(chan events.Event, 4)

	var once sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var event events.Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		received <- event

		if event.ID == "first" {
			once.Do(func() {
				close(firstRequestStarted)
				<-releaseFirstRequest
			})
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := StartForwarder(bus, client.NewHTTPPublisher(server.URL))

	if err := bus.Publish(newForwarderTestEvent("first")); err != nil {
		t.Fatalf("publish first event: %v", err)
	}

	select {
	case <-firstRequestStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("forwarder did not start the first HTTP request")
	}

	if err := bus.Publish(newForwarderTestEvent("second")); err != nil {
		t.Fatalf("publish second event: %v", err)
	}

	stopReturned := make(chan struct{})
	go func() {
		forwarder.Stop()
		close(stopReturned)
	}()

	select {
	case <-stopReturned:
		t.Fatal("Stop returned while the first HTTP request was still blocked")
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseFirstRequest)

	select {
	case <-stopReturned:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop did not return after accepted events were forwarded")
	}

	var gotIDs []string
	for i := 0; i < 2; i++ {
		select {
		case event := <-received:
			gotIDs = append(gotIDs, event.ID)
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for forwarded event %d; received %v", i+1, gotIDs)
		}
	}

	if want := []string{"first", "second"}; !reflect.DeepEqual(gotIDs, want) {
		t.Fatalf("forwarded event order = %v, want %v", gotIDs, want)
	}

	// Repeated Stop must be safe and must return after the worker has exited.
	forwarder.Stop()

	// A publication after Stop must not reach this forwarder.
	if err := bus.Publish(newForwarderTestEvent("after-stop")); err != nil {
		t.Fatalf("publish after-stop event: %v", err)
	}

	select {
	case event := <-received:
		t.Fatalf("forwarder delivered event after Stop returned: %s", event.ID)
	case <-time.After(150 * time.Millisecond):
	}
}

func TestForwarderConcurrentStopWaitsForWorker(t *testing.T) {
	bus := events.NewBus()

	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	var once sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		once.Do(func() {
			close(requestStarted)
			<-releaseRequest
		})
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := StartForwarder(bus, client.NewHTTPPublisher(server.URL))

	if err := bus.Publish(newForwarderTestEvent("concurrent-stop")); err != nil {
		t.Fatalf("publish event: %v", err)
	}

	select {
	case <-requestStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("forwarder did not start the HTTP request")
	}

	const callers = 3
	returned := make(chan struct{}, callers)

	for i := 0; i < callers; i++ {
		go func() {
			forwarder.Stop()
			returned <- struct{}{}
		}()
	}

	select {
	case <-returned:
		t.Fatal("a concurrent Stop returned before the active request finished")
	case <-time.After(100 * time.Millisecond):
	}

	close(releaseRequest)

	for i := 0; i < callers; i++ {
		select {
		case <-returned:
		case <-time.After(3 * time.Second):
			t.Fatalf("Stop caller %d did not return", i+1)
		}
	}
}

func TestForwarderWaitDoesNotInitiateShutdown(t *testing.T) {
	bus := events.NewBus()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := StartForwarder(bus, client.NewHTTPPublisher(server.URL))

	waitReturned := make(chan struct{})
	go func() {
		forwarder.Wait()
		close(waitReturned)
	}()

	select {
	case <-waitReturned:
		t.Fatal("Wait returned before shutdown was requested")
	case <-time.After(100 * time.Millisecond):
	}

	forwarder.Stop()

	select {
	case <-waitReturned:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait did not return after Stop completed")
	}
}

func TestForwarderPublishesDistinctEvents(t *testing.T) {
	bus := events.NewBus()
	received := make(chan string, 2)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var event events.Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			http.Error(w, fmt.Sprintf("decode event: %v", err), http.StatusBadRequest)
			return
		}

		received <- event.ID
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := StartForwarder(bus, client.NewHTTPPublisher(server.URL))

	for _, id := range []string{"one", "two"} {
		if err := bus.Publish(newForwarderTestEvent(id)); err != nil {
			t.Fatalf("publish %s: %v", id, err)
		}
	}

	forwarder.Stop()

	var got []string
	for i := 0; i < 2; i++ {
		select {
		case id := <-received:
			got = append(got, id)
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for event %d; got %v", i+1, got)
		}
	}

	if want := []string{"one", "two"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("received event IDs = %v, want %v", got, want)
	}
}
