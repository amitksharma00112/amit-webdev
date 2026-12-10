package main

import (
	"amit-webdev-api/internal/config"
	"amit-webdev-api/internal/routes"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()
	mux := routes.RegisterRoutes()

	log.Printf("Starting server on http://%s (content dir: %s)", cfg.ServerAddr, cfg.ContentDir)
	if err := http.ListenAndServe(cfg.ServerAddr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
