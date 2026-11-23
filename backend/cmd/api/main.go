package main

import (
	"log"
	"os"

	"github.com/Massoumeh-Mahaei/quoteloop/backend/internal/config"
)

func main() {
	config, err := config.Load()
	if err != nil {
		log.Printf("Error loading configuration: %v", err)
		os.Exit(1)
	}

	log.Println("Configuration loaded!")

	log.Printf("The API is starting on the configured port: %s", config.Port)
}
