package utils

import (
	"database/sql"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/redis/go-redis/v9"
)

// CloseDB safely closes a database connection
func CloseDB(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Printf("Warning: Failed to close database connection: %v", err)
	}
}

// CloseRedis safely closes a Redis connection
func CloseRedis(client *redis.Client) {
	if err := client.Close(); err != nil {
		log.Printf("Warning: Failed to close Redis connection: %v", err)
	}
}

// CloseMigrate safely closes a migrate instance
func CloseMigrate(m *migrate.Migrate) {
	_, err := m.Close()
	if err != nil {
		log.Printf("Warning: Failed to close migrate instance: %v", err)
	}
}
