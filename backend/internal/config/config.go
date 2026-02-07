package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration
type Config struct {
	// Database
	DatabaseURL    string
	MaxConnections int

	// Embedding
	EmbeddingDim   int
	EmbeddingModel string

	// Search
	DefaultLimit  int
	MinSimilarity float64

	// Ingestion
	MaxJSONSize int64

	// Logging
	LogLevel string
}

// Load reads configuration from environment variables with sensible defaults
func Load() (*Config, error) {
	cfg := &Config{
		// Database defaults
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://smallworld:smallworld@localhost:5432/smallworld?sslmode=disable"),
		MaxConnections: getEnvAsInt("MAX_CONNECTIONS", 10),

		// Embedding defaults
		EmbeddingDim:   getEnvAsInt("EMBEDDING_DIM", 1536),
		EmbeddingModel: getEnv("EMBEDDING_MODEL", "text-embedding-ada-002"),

		// Search defaults
		DefaultLimit:  getEnvAsInt("DEFAULT_LIMIT", 10),
		MinSimilarity: getEnvAsFloat("MIN_SIMILARITY", 0.7),

		// Ingestion defaults
		MaxJSONSize: getEnvAsInt64("MAX_JSON_SIZE", 10485760), // 10MB

		// Logging defaults
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate checks that all configuration values are valid
func (c *Config) Validate() error {
	// Validate database configuration
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL cannot be empty")
	}
	if c.MaxConnections <= 0 {
		return fmt.Errorf("MAX_CONNECTIONS must be positive, got %d", c.MaxConnections)
	}

	// Validate embedding configuration
	if c.EmbeddingDim <= 0 {
		return fmt.Errorf("EMBEDDING_DIM must be positive, got %d", c.EmbeddingDim)
	}
	if c.EmbeddingModel == "" {
		return fmt.Errorf("EMBEDDING_MODEL cannot be empty")
	}

	// Validate search configuration
	if c.DefaultLimit <= 0 {
		return fmt.Errorf("DEFAULT_LIMIT must be positive, got %d", c.DefaultLimit)
	}
	if c.MinSimilarity < 0 || c.MinSimilarity > 1 {
		return fmt.Errorf("MIN_SIMILARITY must be between 0 and 1, got %f", c.MinSimilarity)
	}

	// Validate ingestion configuration
	if c.MaxJSONSize <= 0 {
		return fmt.Errorf("MAX_JSON_SIZE must be positive, got %d", c.MaxJSONSize)
	}

	// Validate logging configuration
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("LOG_LEVEL must be one of [debug, info, warn, error], got %s", c.LogLevel)
	}

	return nil
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt retrieves an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvAsInt64 retrieves an environment variable as an int64 or returns a default value
func getEnvAsInt64(key string, defaultValue int64) int64 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvAsFloat retrieves an environment variable as a float64 or returns a default value
func getEnvAsFloat(key string, defaultValue float64) float64 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return defaultValue
	}
	return value
}
