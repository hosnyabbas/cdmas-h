package events

import "testing"

func TestStreamPublishSubscribe(t *testing.T) {

	stream := NewStream()

	ch := stream.Subscribe()

	stream.Publish(Event{
		Type: DomainDeactivated,
	})

	event := <-ch

	if event.Type != DomainDeactivated {

		t.Fatal(
			"expected DomainDeactivated event",
		)
	}
}
