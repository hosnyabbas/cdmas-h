package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/hosny/CDHMAS/internal/events"
)

var upgrader = websocket.Upgrader{

	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Internal event bus for the visualizer process.
// External events received through /publish
// are broadcast to WebSocket clients.
var eventBus = events.NewBus()

// WebSocket endpoint for browser clients
func eventsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	conn, err := upgrader.Upgrade(
		w,
		r,
		nil,
	)

	if err != nil {
		log.Println(err)
		return
	}

	defer conn.Close()

	fmt.Println(
		"Visualizer connected",
	)

	channel := eventBus.Subscribe()

	for {

		event := <-channel

		err := conn.WriteJSON(
			event,
		)

		if err != nil {
			return
		}
	}
}

// HTTP endpoint for external event producers
// (Planner, Blockchain adapter, etc.)
func publishEventHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	var event events.Event

	err := json.NewDecoder(
		r.Body,
	).Decode(
		&event,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	fmt.Println(
		"Received event:",
		event.Type,
	)

	eventBus.Publish(
		event,
	)

	w.WriteHeader(
		http.StatusOK,
	)
}

func main() {

	http.HandleFunc(
		"/events",
		eventsHandler,
	)

	http.HandleFunc(
		"/publish",
		publishEventHandler,
	)

	fmt.Println(
		"Visualizer server running on :8080",
	)

	fmt.Println(
		"WebSocket endpoint: ws://localhost:8080/events",
	)

	fmt.Println(
		"Event receiver: POST http://localhost:8080/publish",
	)

	log.Fatal(
		http.ListenAndServe(
			":8080",
			nil,
		),
	)
}
