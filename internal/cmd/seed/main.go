package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"

	"podcast/internal/database"
	"podcast/internal/seeder"
)

// main runs the seeder and exits with an error status on failure.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run loads configuration, connects to the database, and seeds sample records.
func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	seedPassword := os.Getenv("SEED_PASSWORD")
	if strings.TrimSpace(seedPassword) == "" {
		return errors.New("set SEED_PASSWORD in .env before running the seeder")
	}

	db, err := database.Connect()
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get postgres connection pool: %w", err)
	}
	defer sqlDB.Close()

	summary, err := seeder.Seed(db, seedPassword)
	if err != nil {
		return err
	}

	fmt.Printf(
		"Ensured %d users (%d admins), %d categories, and %d podcasts.\n",
		summary.Users,
		summary.Admins,
		summary.Categories,
		summary.Podcasts,
	)
	return nil
}
