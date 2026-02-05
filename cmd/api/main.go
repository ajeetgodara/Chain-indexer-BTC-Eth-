package main

import (
	"chain-indexer/internal/api"
	"chain-indexer/internal/config"
	"chain-indexer/internal/db"
	"log"
)

func main() {
	cfg := config.LoadConfig()
	database := db.InitDB(cfg.DBURL)
	defer database.Close()

	server := api.NewServer(database)
	log.Println("Starting REST API on port 8080")
	if err := server.Start("8080"); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
}
