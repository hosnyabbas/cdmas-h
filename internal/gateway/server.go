package gateway

import "net/http"

type Server struct {
	hub *Hub

	mux *http.ServeMux
}

func NewServer() *Server {

	s := &Server{
		hub: NewHub(),
		mux: http.NewServeMux(),
	}

	s.registerRoutes()

	return s
}

func (s *Server) Hub() *Hub {
	return s.hub
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(
		addr,
		s.mux,
	)
}
