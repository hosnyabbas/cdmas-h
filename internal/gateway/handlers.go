package gateway

import (
	"encoding/json"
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

func (s *Server) registerRoutes() {

	s.mux.HandleFunc(
		"/publish",
		s.publishHandler,
	)

	s.mux.HandleFunc(
		"/events",
		s.eventsHandler,
	)
}

func (s *Server) publishHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {

		http.Error(
			w,
			"POST required",
			http.StatusMethodNotAllowed,
		)

		return
	}

	var event events.Event

	err := json.NewDecoder(
		r.Body,
	).Decode(&event)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	s.hub.Publish(event)

	w.WriteHeader(http.StatusOK)
}

func (s *Server) eventsHandler(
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

	subscriber := s.hub.Subscribe()
	defer s.hub.Unsubscribe(subscriber.ID)

	log.Println(
		"Subscriber connected:",
		subscriber.ID,
	)

	for event := range subscriber.Events {

		err := conn.WriteJSON(event)

		if err != nil {
			return
		}
	}
}
