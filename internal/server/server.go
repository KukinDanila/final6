package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger     *log.Logger
	HTTPServer *http.Server
}

func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.IndexHandler(logger))
	mux.HandleFunc("/upload", handlers.UploadHandler(logger))

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		logger:     logger,
		HTTPServer: httpServer,
	}
}

func (s *Server) Start() error {
	s.logger.Printf("Starting server on %s", s.HTTPServer.Addr)
	return s.HTTPServer.ListenAndServe()
}

func (s *Server) Stop() error {
	s.logger.Println("Stopping server")
	return s.HTTPServer.Close()
}
