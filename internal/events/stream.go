package events

import "sync"

type Stream struct {
	subscribers []chan Event
	mutex       sync.RWMutex
}

func NewStream() *Stream {

	return &Stream{
		subscribers: make([]chan Event, 0),
	}
}

func (s *Stream) Subscribe() <-chan Event {

	s.mutex.Lock()
	defer s.mutex.Unlock()

	ch := make(chan Event, 10)

	s.subscribers = append(
		s.subscribers,
		ch,
	)

	return ch
}

func (s *Stream) Publish(event Event) {

	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, subscriber := range s.subscribers {

		subscriber <- event
	}
}
