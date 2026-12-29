package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	PublicBaseURL   string
	QueryTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// Load reads every setting and reports all problems at once
// So bad deployment is fixed in one attempt instead of checking every variable
func Load() (Config, error) {
	queryTimeout, queryErr := durationOrDefault("QUERY_TIMEOUT", 2*time.Second)
	shutdownTimeout, shutdownErr := durationOrDefault("SHUTDOWN_TIMEOUT", 10*time.Second)

	cfg := Config{
		HTTPAddr:        stringOrDefault("HTTP_ADDR", ":8080"), 
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		PublicBaseURL:   stringOrDefault("PUBLIC_BASE_URL", "http://localhost:8080"),
		QueryTimeout:    queryTimeout,
		ShutdownTimeout: shutdownTimeout,
	}

	var databaseErr error
	if cfg.DatabaseURL == "" {
		databaseErr = errors.New("DATABASE_URL is required")
	}

	if err := errors.Join(databaseErr, queryErr, shutdownErr); err != nil {
		return Config{}, fmt.Errorf("loading config: %w", err)
	}
	
	return cfg, nil
}

func stringOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Fixed: Returns (time.Duration, error) and accepts time.Duration as fallback
func durationOrDefault(key string, fallback time.Duration) (time.Duration, error) {
	// Fixed: Separated assignment from the if condition
	value := os.Getenv(key)
	
	if value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%s: must be positive, got %s", key, duration)
	}
	
	return duration, nil
}
