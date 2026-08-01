package events

import (
	"sync"

	"github.com/hosny/CDHMAS/internal/logger"
)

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

	ch := make(chan Event, 200)

	b.subscribers = append(
		b.subscribers,
		ch,
	)

	logger.Debugf(
		"Event subscriber registered (total=%d)",
		len(b.subscribers),
	)

	return ch
}

func (b *Bus) Publish(e Event) {

	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.sequence++
	e.Sequence = b.sequence

	logger.Debugf(
		"Publishing event %s (mission=%s, seq=%d, subscribers=%d)",
		e.Type,
		e.MissionID,
		e.Sequence,
		len(b.subscribers),
	)

	for i, ch := range b.subscribers {

		logger.Debugf(
			"Delivering %s to subscriber %d",
			e.Type,
			i,
		)

		ch <- e

		logger.Debugf(
			"Delivered %s to subscriber %d",
			e.Type,
			i,
		)
	}
}
