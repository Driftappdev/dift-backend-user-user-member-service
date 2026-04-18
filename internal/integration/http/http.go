package http

import (
	"context"
	"log"
	"net/http"
	"time"
)

type Server struct {
	server *http.Server
}

type Config struct {
	Address string
	Handler http.Handler
}

func NewServer(cfg Config) *Server {

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      cfg.Handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		server: srv,
	}
}

func (s *Server) Start() error {

	log.Println("[HTTP] server starting at", s.server.Addr)

	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {

	log.Println("[HTTP] server shutting down")

	return s.server.Shutdown(ctx)
}
