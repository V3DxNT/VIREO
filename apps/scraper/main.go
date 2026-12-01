package main

import (
	"github.com/V3DxNT/VIREO/apps/scraper/server"
)

func main() {
	s := server.CreateServer()

	server.RegisterRoutes(s)

	s.Server.ListenAndServe()
}
