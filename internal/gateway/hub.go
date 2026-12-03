package gateway

import (
	"sync"

	"github.com/google/uuid"

	"github.com/hosnyabbas/cdmas-h/internal/events"
)

type Hub struct {
	mu sync.RWMutex

	subscribers map[string]*Subscriber
}

func NewHub() *Hub {

	return &Hub{
		subscribers: make(map[string]*Subscriber),
	}
}

// Subscribe registers a new subscriber and returns it.
func (h *Hub) Subscribe() *Subscriber {

	subscriber := &Subscriber{
		ID: uuid.NewString(),

		Events: make(chan events.Event, 20),
	}

	h.mu.Lock()
	h.subscribers[subscriber.ID] = subscriber
	h.mu.Unlock()

	return subscriber
}

// Unsubscribe removes a subscriber.
func (h *Hub) Unsubscribe(id string) {

	h.mu.Lock()
	defer h.mu.Unlock()

	subscriber, ok := h.subscribers[id]
	if !ok {
		return
	}

	close(subscriber.Events)

	delete(h.subscribers, id)
}

// Publish broadcasts an event to all subscribers.
func (h *Hub) Publish(event events.Event) {

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, subscriber := range h.subscribers {

		select {

		case subscriber.Events <- event:

		default:
			// Skip slow subscribers to avoid blocking the publisher.
		}
	}
}

// SubscriberCount returns the number of active subscribers.
func (h *Hub) SubscriberCount() int {

	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.subscribers)
}
