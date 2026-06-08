package main

import (
	"log"
	"net/http"

	"github.com/kolozjnr/techgistblog/internal/config"
	"github.com/kolozjnr/techgistblog/internal/database"
	"github.com/kolozjnr/techgistblog/internal/routes"
)

func main() {
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	router := routes.SetupRoutes(db)
	log.Println("Server running on:" + cfg.AppPort)
	http.ListenAndServe(":"+cfg.AppPort, router)
}
