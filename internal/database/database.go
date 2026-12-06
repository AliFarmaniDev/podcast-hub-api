package database

import (
	"fmt"
	"os"

	"podcast/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens PostgreSQL, verifies connectivity, and applies model migrations.
func Connect() (*gorm.DB, error) {
	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "5432")
	user := envOrDefault("DB_USER", "postgres")
	password := envOrDefault("DB_PASSWORD", "")
	name := envOrDefault("DB_NAME", "podcast")
	sslMode := envOrDefault("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, name, sslMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get postgres connection pool: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Category{}, &models.Podcast{}, &models.Guest{}, &models.Banner{}); err != nil {
		return nil, fmt.Errorf("migrate database schema: %w", err)
	}

	return db, nil
}

// envOrDefault reads a non-empty environment value or returns its fallback.
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
