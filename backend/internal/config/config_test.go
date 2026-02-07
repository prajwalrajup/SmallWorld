package config

import (
	"os"
	"testing"
)

func TestLoad_WithDefaults(t *testing.T) {
	// Clear any existing environment variables
	clearEnv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Verify defaults
	if cfg.DatabaseURL != "postgres://smallworld:smallworld@localhost:5432/smallworld?sslmode=disable" {
		t.Errorf("Expected default DatabaseURL, got %s", cfg.DatabaseURL)
	}
	if cfg.MaxConnections != 10 {
		t.Errorf("Expected MaxConnections=10, got %d", cfg.MaxConnections)
	}
	if cfg.EmbeddingDim != 1536 {
		t.Errorf("Expected EmbeddingDim=1536, got %d", cfg.EmbeddingDim)
	}
	if cfg.EmbeddingModel != "text-embedding-ada-002" {
		t.Errorf("Expected EmbeddingModel=text-embedding-ada-002, got %s", cfg.EmbeddingModel)
	}
	if cfg.DefaultLimit != 10 {
		t.Errorf("Expected DefaultLimit=10, got %d", cfg.DefaultLimit)
	}
	if cfg.MinSimilarity != 0.7 {
		t.Errorf("Expected MinSimilarity=0.7, got %f", cfg.MinSimilarity)
	}
	if cfg.MaxJSONSize != 10485760 {
		t.Errorf("Expected MaxJSONSize=10485760, got %d", cfg.MaxJSONSize)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("Expected LogLevel=info, got %s", cfg.LogLevel)
	}
}

func TestLoad_WithEnvironmentVariables(t *testing.T) {
	// Set environment variables
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5433/test")
	os.Setenv("MAX_CONNECTIONS", "20")
	os.Setenv("EMBEDDING_DIM", "768")
	os.Setenv("EMBEDDING_MODEL", "custom-model")
	os.Setenv("DEFAULT_LIMIT", "50")
	os.Setenv("MIN_SIMILARITY", "0.8")
	os.Setenv("MAX_JSON_SIZE", "5242880")
	os.Setenv("LOG_LEVEL", "debug")
	defer clearEnv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Verify environment variables are used
	if cfg.DatabaseURL != "postgres://test:test@localhost:5433/test" {
		t.Errorf("Expected custom DatabaseURL, got %s", cfg.DatabaseURL)
	}
	if cfg.MaxConnections != 20 {
		t.Errorf("Expected MaxConnections=20, got %d", cfg.MaxConnections)
	}
	if cfg.EmbeddingDim != 768 {
		t.Errorf("Expected EmbeddingDim=768, got %d", cfg.EmbeddingDim)
	}
	if cfg.EmbeddingModel != "custom-model" {
		t.Errorf("Expected EmbeddingModel=custom-model, got %s", cfg.EmbeddingModel)
	}
	if cfg.DefaultLimit != 50 {
		t.Errorf("Expected DefaultLimit=50, got %d", cfg.DefaultLimit)
	}
	if cfg.MinSimilarity != 0.8 {
		t.Errorf("Expected MinSimilarity=0.8, got %f", cfg.MinSimilarity)
	}
	if cfg.MaxJSONSize != 5242880 {
		t.Errorf("Expected MaxJSONSize=5242880, got %d", cfg.MaxJSONSize)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("Expected LogLevel=debug, got %s", cfg.LogLevel)
	}
}

func TestValidate_InvalidMaxConnections(t *testing.T) {
	cfg := &Config{
		DatabaseURL:    "postgres://test",
		MaxConnections: -1,
		EmbeddingDim:   1536,
		EmbeddingModel: "test",
		DefaultLimit:   10,
		MinSimilarity:  0.7,
		MaxJSONSize:    1000,
		LogLevel:       "info",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for negative MaxConnections")
	}
}

func TestValidate_InvalidEmbeddingDim(t *testing.T) {
	cfg := &Config{
		DatabaseURL:    "postgres://test",
		MaxConnections: 10,
		EmbeddingDim:   0,
		EmbeddingModel: "test",
		DefaultLimit:   10,
		MinSimilarity:  0.7,
		MaxJSONSize:    1000,
		LogLevel:       "info",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for zero EmbeddingDim")
	}
}

func TestValidate_InvalidMinSimilarity(t *testing.T) {
	cfg := &Config{
		DatabaseURL:    "postgres://test",
		MaxConnections: 10,
		EmbeddingDim:   1536,
		EmbeddingModel: "test",
		DefaultLimit:   10,
		MinSimilarity:  1.5,
		MaxJSONSize:    1000,
		LogLevel:       "info",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for MinSimilarity > 1")
	}
}

func TestValidate_InvalidLogLevel(t *testing.T) {
	cfg := &Config{
		DatabaseURL:    "postgres://test",
		MaxConnections: 10,
		EmbeddingDim:   1536,
		EmbeddingModel: "test",
		DefaultLimit:   10,
		MinSimilarity:  0.7,
		MaxJSONSize:    1000,
		LogLevel:       "invalid",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for invalid LogLevel")
	}
}

func TestValidate_EmptyDatabaseURL(t *testing.T) {
	cfg := &Config{
		DatabaseURL:    "",
		MaxConnections: 10,
		EmbeddingDim:   1536,
		EmbeddingModel: "test",
		DefaultLimit:   10,
		MinSimilarity:  0.7,
		MaxJSONSize:    1000,
		LogLevel:       "info",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for empty DatabaseURL")
	}
}

func TestValidate_EmptyEmbeddingModel(t *testing.T) {
	cfg := &Config{
		DatabaseURL:    "postgres://test",
		MaxConnections: 10,
		EmbeddingDim:   1536,
		EmbeddingModel: "",
		DefaultLimit:   10,
		MinSimilarity:  0.7,
		MaxJSONSize:    1000,
		LogLevel:       "info",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for empty EmbeddingModel")
	}
}

// clearEnv clears all configuration-related environment variables
func clearEnv() {
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("MAX_CONNECTIONS")
	os.Unsetenv("EMBEDDING_DIM")
	os.Unsetenv("EMBEDDING_MODEL")
	os.Unsetenv("DEFAULT_LIMIT")
	os.Unsetenv("MIN_SIMILARITY")
	os.Unsetenv("MAX_JSON_SIZE")
	os.Unsetenv("LOG_LEVEL")
}
