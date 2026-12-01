package server

import "github.com/V3DxNT/VIREO/apps/scraper/server/handlers"

func RegisterRoutes(server *Server) {

	server.Mux.HandleFunc("GET /health", handlers.HealthHandler)

	server.Mux.HandleFunc("POST /scrape", handlers.ScraperHandler)

}
