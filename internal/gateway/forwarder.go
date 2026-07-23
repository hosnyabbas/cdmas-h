package gateway

import (
	"sync"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/events/client"
)

type Forwarder struct {
	wg sync.WaitGroup
}

func StartForwarder(
	bus *events.Bus,
	publisher *client.HTTPPublisher,
) *Forwarder {

	f := &Forwarder{}

	ch := bus.Subscribe()

	go func() {

		for event := range ch {

			f.wg.Add(1)

			go func(e events.Event) {

				defer f.wg.Done()

				println(
					"FORWARDER START:",
					string(e.Type),
				)

				err := publisher.Publish(e)

				if err != nil {
					println(
						"FORWARD ERROR:",
						err.Error(),
					)
				}

				println(
					"FORWARDER DONE:",
					string(e.Type),
				)

			}(event)

		}

	}()

	return f
}

func (f *Forwarder) Wait() {

	f.wg.Wait()

}
