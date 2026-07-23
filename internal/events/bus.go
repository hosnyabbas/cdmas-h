package events

import "sync"

type Bus struct {
	subscribers []chan Event

	mutex sync.RWMutex
}

func NewBus() *Bus {

	return &Bus{
		subscribers: make([]chan Event, 0),
	}
}

func (b *Bus) Subscribe() <-chan Event {

	b.mutex.Lock()
	defer b.mutex.Unlock()

	ch := make(chan Event, 20)

	b.subscribers = append(
		b.subscribers,
		ch,
	)

	return ch
}

func (b *Bus) Publish(e Event) {

	b.mutex.RLock()
	defer b.mutex.RUnlock()

	for _, ch := range b.subscribers {

		ch <- e
	}

}
