package main

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
	"podcast/internal/database"
	"podcast/internal/server"
)

// main loads local configuration, connects to PostgreSQL, and starts the API.
func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	if err := server.Start(db); err != nil {
		log.Fatal(err)
	}
}
