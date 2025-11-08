package main

import (
	"log"
	"os"

	"github.com/didanslmn/movie-reservation-api/config"
	"github.com/didanslmn/movie-reservation-api/router"
)

func main() {
	config.LoadEnv()
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatalf("JWT_SECRET environment variable is not set")
	}
	r := router.SetupRouter(db, jwtSecret)
	if r == nil {
		log.Fatalf("Failed to setup router")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default port
	}

	log.Printf("Server running at http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
