package gateway

import "github.com/hosnyabbas/cdmas-h/internal/events"

type Subscriber struct {
	ID string

	Events chan events.Event
}
