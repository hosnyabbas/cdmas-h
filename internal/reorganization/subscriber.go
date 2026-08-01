package reorganization

import "github.com/hosny/CDHMAS/internal/events"

type Subscriber struct {
	bus *events.Bus

	service *Service
}

func NewSubscriber(
	bus *events.Bus,
	service *Service,
) *Subscriber {

	return &Subscriber{
		bus:     bus,
		service: service,
	}
}

func (s *Subscriber) Start() {

	ch := s.bus.Subscribe()

	go func() {

		for event := range ch {

			if event.Type == events.SituationCreated ||
        event.Type == events.SituationUpdated {

        s.service.HandleSituationUpdate(event)
}
		}

	}()

}
