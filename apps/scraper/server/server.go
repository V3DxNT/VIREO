package server

import (
	"net/http"
	"time"
)

type Server struct {
	Mux    *http.ServeMux
	Server *http.Server
}

func CreateServer() *Server {
	mux := http.NewServeMux()
	s := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      180 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	server := &Server{
		Mux:    mux,
		Server: s,
	}

	return server
}
