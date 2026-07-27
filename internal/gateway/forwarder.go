package gateway

import (
    "log"
    "sync"

    "github.com/hosny/CDHMAS/internal/events"
    "github.com/hosny/CDHMAS/internal/events/client"
)

type Forwarder struct {
    wg sync.WaitGroup
}

func StartForwarder(
    bus *events.Bus,
    publisher *client.HTTPPublisher,
) *Forwarder {

    f := &Forwarder{}

    ch := bus.Subscribe()

    go func() {
        for event := range ch {

            log.Println("FORWARDER:", event.Type)

            f.wg.Add(1)

            go func(e events.Event) {
                defer f.wg.Done()

                if err := publisher.Publish(e); err != nil {
                    log.Println("FORWARD ERROR:", err)
                }
            }(event)
        }
    }()

    return f
}

func (f *Forwarder) Wait() {
    f.wg.Wait()
}