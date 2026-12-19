// Package config provides small helpers to read the service configuration
// from environment variables.
package config

import (
	"fmt"
	"os"
)

// Get returns the value of the environment variable or fallback when it is
// missing or empty.
func Get(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Port returns the port the service should listen on.
func Port(defaultPort string) string {
	return Get("SERVICE_PORT", defaultPort)
}

// Database returns the logical database the service works with.
func Database(defaultName string) string {
	return Get("DB_NAME", defaultName)
}

// PostgresDSN builds a connection string for the given logical database.
func PostgresDSN(database string) string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		Get("DB_HOST", "localhost"),
		Get("DB_PORT", "5432"),
		Get("DB_USER", "program"),
		Get("DB_PASSWORD", "test"),
		database,
	)
}
