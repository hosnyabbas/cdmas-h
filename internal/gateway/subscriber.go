package gateway

import "github.com/hosny/CDHMAS/internal/events"

type Subscriber struct {
	ID string

	Events chan events.Event
}
