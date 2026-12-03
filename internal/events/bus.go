package events

import (
	"errors"
	"fmt"
	"sync"

	"github.com/hosnyabbas/cdmas-h/internal/logger"
)

const subscriberQueueCapacity = 200

var ErrSubscriberQueueFull = errors.New("event subscriber queue full")

// Bus distributes events to independently buffered subscriber queues.
//
// The mutex protects subscription membership, event sequencing, and queue
// insertion. Queue insertion is always non-blocking, so a slow subscriber
// cannot indefinitely block publishers or unrelated subscribers.
type Bus struct {
	mutex sync.Mutex

	subscribers []*Subscription
	sequence    uint64
	nextID      uint64
}

// Subscription is an independently managed event subscription.
//
// The bus owns the channel and never closes it. Consumers may continue
// receiving already-accepted events after unsubscription.
type Subscription struct {
	bus    *Bus
	id     uint64
	ch     chan Event
	active bool
}

// NewBus creates an event bus.
func NewBus() *Bus {
	return &Bus{
		subscribers: make([]*Subscription, 0),
	}
}

// Subscribe preserves the legacy channel-based subscription API.
//
// New lifecycle-managed consumers should use SubscribeWithCancel so that
// they can explicitly release their subscription.
func (b *Bus) Subscribe() <-chan Event {
	return b.SubscribeWithCancel().C()
}

// SubscribeWithCancel registers a subscriber and returns its lifecycle handle.
func (b *Bus) SubscribeWithCancel() *Subscription {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	b.nextID++

	sub := &Subscription{
		bus:    b,
		id:     b.nextID,
		ch:     make(chan Event, subscriberQueueCapacity),
		active: true,
	}

	b.subscribers = append(b.subscribers, sub)

	logger.Debugf(
		"Event subscriber registered (id=%d, total=%d, capacity=%d)",
		sub.id,
		len(b.subscribers),
		subscriberQueueCapacity,
	)

	return sub
}

// C returns the receive-only event channel.
func (s *Subscription) C() <-chan Event {
	return s.ch
}

// Unsubscribe prevents future events from being accepted by this subscription.
//
// Events accepted before this call remain available in the channel. The bus
// does not close the channel or wait for the consumer's application-level
// event handler to finish.
func (s *Subscription) Unsubscribe() {
	s.UnsubscribeAndWait()
}

// UnsubscribeAndWait removes the subscription and establishes a delivery
// barrier.
//
// Publish and unsubscription use the same bus mutex. Therefore, when this
// method returns, no publisher can still be inserting an event into this
// subscription, and no subsequent publisher can insert another event.
//
// Previously accepted events remain buffered and may be drained by the
// consumer. This method does not wait for application-level processing.
func (s *Subscription) UnsubscribeAndWait() {
	if s == nil || s.bus == nil {
		return
	}

	b := s.bus
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if !s.active {
		return
	}

	s.active = false

	for i, candidate := range b.subscribers {
		if candidate == s {
			b.subscribers = append(
				b.subscribers[:i],
				b.subscribers[i+1:]...,
			)
			break
		}
	}

	logger.Debugf(
		"Event subscriber unregistered (id=%d, total=%d)",
		s.id,
		len(b.subscribers),
	)
}

// Publish assigns a sequence number and attempts non-blocking delivery to
// every active subscriber.
//
// A full subscriber queue rejects that subscriber's copy of the event.
// Delivery to other subscribers is still attempted. The returned error
// identifies queue overflow; callers publishing critical events should
// handle this error explicitly.
//
// Sequence numbers are assigned in publication order. Each subscriber
// receives accepted events in that same order.
func (b *Bus) Publish(e Event) error {
	b.mutex.Lock()

	b.sequence++
	e.Sequence = b.sequence

	subscriberCount := len(b.subscribers)
	var deliveryErrors []error

	for _, sub := range b.subscribers {
		if !sub.active {
			continue
		}

		select {
		case sub.ch <- e:
			// Event accepted by this subscriber's bounded queue.
		default:
			deliveryErrors = append(
				deliveryErrors,
				fmt.Errorf(
					"%w: subscriber=%d sequence=%d event=%s mission=%s",
					ErrSubscriberQueueFull,
					sub.id,
					e.Sequence,
					e.Type,
					e.MissionID,
				),
			)
		}
	}

	b.mutex.Unlock()

	logger.Debugf(
		"Published event %s (mission=%s, seq=%d, subscribers=%d, errors=%d)",
		e.Type,
		e.MissionID,
		e.Sequence,
		subscriberCount,
		len(deliveryErrors),
	)

	return errors.Join(deliveryErrors...)
}
