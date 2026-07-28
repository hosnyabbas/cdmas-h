package events

import "sync"

type Bus struct {
	subscribers []chan Event

	mutex sync.RWMutex

	sequence uint64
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

	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.sequence++

	e.Sequence = b.sequence

	println(
		"BUS PUBLISH:",
		string(e.Type),
		e.MissionID,
		"Subscribers:",
		len(b.subscribers),
	)

	for i, ch := range b.subscribers {

		println(" -> sending to subscriber", i)

		ch <- e

		println(" <- delivered to subscriber", i)
	}
}
