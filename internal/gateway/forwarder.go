package gateway

import (
	"log"
	"sync"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/events/client"
)

type Forwarder struct {
	subscription *events.Subscription
	stop         chan struct{}
	done         chan struct{}

	mu      sync.Mutex
	stopped bool
}

func StartForwarder(
	bus *events.Bus,
	publisher *client.HTTPPublisher,
) *Forwarder {
	f := &Forwarder{
		subscription: bus.SubscribeWithCancel(),
		stop:         make(chan struct{}),
		done:         make(chan struct{}),
	}

	go f.run(publisher)

	return f
}

func (f *Forwarder) run(publisher *client.HTTPPublisher) {
	defer close(f.done)

	for {
		select {
		case event := <-f.subscription.C():
			f.forward(publisher, event)

		case <-f.stop:
			// Unsubscription has established a delivery barrier.
			// Drain every event accepted before that barrier.
			for {
				select {
				case event := <-f.subscription.C():
					f.forward(publisher, event)
				default:
					return
				}
			}
		}
	}
}

func (f *Forwarder) forward(
	publisher *client.HTTPPublisher,
	event events.Event,
) {
	log.Println("FORWARDER:", event.Type)

	if err := publisher.Publish(event); err != nil {
		log.Println("FORWARD ERROR:", err)
	}
}

// Stop prevents future delivery, drains accepted events, and waits
// for the forwarding worker to finish. It is safe to call concurrently
// or more than once.
func (f *Forwarder) Stop() {
	f.mu.Lock()

	if f.stopped {
		done := f.done
		f.mu.Unlock()
		<-done
		return
	}

	f.stopped = true
	f.subscription.UnsubscribeAndWait()
	close(f.stop)

	f.mu.Unlock()

	<-f.done
}

// Wait blocks until the forwarding worker exits.
// It does not initiate shutdown.
func (f *Forwarder) Wait() {
	<-f.done
}
