package gateway

import (
	"log"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/events/client"
)

type Forwarder struct {
	done chan struct{}
}

func StartForwarder(
	bus *events.Bus,
	publisher *client.HTTPPublisher,
) *Forwarder {

	f := &Forwarder{
		done: make(chan struct{}),
	}

	ch := bus.Subscribe()

	go func() {

		for event := range ch {

			log.Println("FORWARDER:", event.Type)

			if err := publisher.Publish(event); err != nil {
				log.Println("FORWARD ERROR:", err)
			}
		}

	}()

	return f
}

func (f *Forwarder) Wait() {

	<-f.done

}
