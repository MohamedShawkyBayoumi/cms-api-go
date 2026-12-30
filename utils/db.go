package utils

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	"cms-backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ConnectDB opens PostgreSQL and synchronizes the schema only in development.
func ConnectDB() (*gorm.DB, error) {
	env := getEnv("ENV", "development")
	dsn, err := databaseURL(env)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL: %w", err)
	}

	if err := migrateDevelopment(db, env); err != nil {
		if pool, poolErr := db.DB(); poolErr == nil {
			_ = pool.Close()
		}
		return nil, err
	}
	return db, nil
}

func databaseURL(env string) (string, error) {
	var mode string
	switch env {
	case "development":
		mode = getEnv("DB_SSLMODE", "disable")
	case "production":
		mode = getEnv("DB_SSLMODE", "require")
		switch mode {
		case "require", "verify-ca", "verify-full":
		default:
			return "", fmt.Errorf("production DB_SSLMODE must be require, verify-ca or verify-full")
		}
	default:
		return "", fmt.Errorf("unsupported ENV %q: expected development or production", env)
	}

	dsn := url.URL{
		Scheme:   "postgres",
		Host:     net.JoinHostPort(getEnv("DB_HOST", "127.0.0.1"), getEnv("DB_PORT", "5432")),
		User:     url.UserPassword(getEnv("DB_USER", "postgres"), getEnv("DB_PASSWORD", "somepassword")),
		Path:     "/" + getEnv("DB_NAME", "cms"),
		RawQuery: url.Values{"sslmode": {mode}, "TimeZone": {"UTC"}}.Encode(),
	}
	return dsn.String(), nil
}

type schemaMigrator interface {
	AutoMigrate(...any) error
}

func migrateDevelopment(db schemaMigrator, env string) error {
	if env == "development" {
		log.Println("Running AutoMigrate...")
		if err := db.AutoMigrate(&models.Page{}, &models.Post{}, &models.Media{}); err != nil {
			return fmt.Errorf("auto-migrate development schema: %w", err)
		}
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
