package reorganization

import (
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"log"
	"sync"
)

type Subscriber struct {
	bus     *events.Bus
	service *Service

	handleSituationUpdate func(events.Event) error
	reportError           func(error)

	mu           sync.Mutex
	subscription *events.Subscription
	stop         chan struct{}
	done         chan struct{}
	started      bool
	stopped      bool
}

func NewSubscriber(
	bus *events.Bus,
	service *Service,
) *Subscriber {
	return &Subscriber{
		bus:                   bus,
		service:               service,
		handleSituationUpdate: service.HandleSituationUpdate,
		reportError: func(err error) {
			log.Printf("Reorganization subscriber: %v", err)
		},
	}
}

// Start starts the subscriber worker. Repeated calls are harmless.
func (s *Subscriber) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started || s.stopped {
		return
	}

	s.subscription = s.bus.SubscribeWithCancel()
	s.stop = make(chan struct{})
	s.done = make(chan struct{})
	s.started = true

	go s.run()
}

func (s *Subscriber) run() {
	defer close(s.done)

	for {
		select {
		case event := <-s.subscription.C():
			s.handle(event)

		case <-s.stop:
			// Unsubscription has established a delivery barrier.
			// Drain every event accepted before that barrier.
			for {
				select {
				case event := <-s.subscription.C():
					s.handle(event)
				default:
					return
				}
			}
		}
	}
}

func (s *Subscriber) handle(event events.Event) {
	if event.Type != events.SituationCreated &&
		event.Type != events.SituationUpdated {
		return
	}

	if s.handleSituationUpdate == nil {
		return
	}

	if err := s.handleSituationUpdate(event); err != nil {
		if s.reportError != nil {
			s.reportError(err)
		} else {
			log.Printf("Reorganization subscriber: %v", err)
		}
	}
}

// Stop prevents future delivery, drains accepted events, and waits for
// the worker to finish. It is safe to call more than once.
func (s *Subscriber) Stop() {
	s.mu.Lock()

	if !s.started {
		s.stopped = true
		s.mu.Unlock()
		return
	}

	if s.stopped {
		done := s.done
		s.mu.Unlock()
		<-done
		return
	}

	s.stopped = true
	subscription := s.subscription
	stop := s.stop
	done := s.done

	// Establish the delivery barrier before asking the worker to drain.
	subscription.UnsubscribeAndWait()
	close(stop)

	s.mu.Unlock()

	<-done
}

// Wait blocks until the subscriber worker exits.
// It does not initiate shutdown.
func (s *Subscriber) Wait() {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return
	}
	done := s.done
	s.mu.Unlock()

	<-done
}
