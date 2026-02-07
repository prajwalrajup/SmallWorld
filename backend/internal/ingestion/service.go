package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"smallworld/internal/embedding"
	"smallworld/internal/errors"
	"smallworld/internal/models"
	"smallworld/internal/repository"

	"github.com/google/uuid"
)

// Service handles object ingestion with embedding generation
type Service struct {
	repo      repository.Repository
	generator embedding.Generator
	logger    *slog.Logger
}

// NewService creates a new ingestion service
func NewService(repo repository.Repository, generator embedding.Generator, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:      repo,
		generator: generator,
		logger:    logger,
	}
}

// Ingest accepts a JSON object, generates embedding, and persists to database
// If embedding generation fails, the object is still persisted with status="pending"
func (s *Service) Ingest(ctx context.Context, data map[string]interface{}) (*models.Object, error) {
	// Check context cancellation
	if ctx.Err() != nil {
		return nil, fmt.Errorf("context cancelled before ingestion: %w", ctx.Err())
	}

	// Validate JSON input
	if err := s.validateJSON(data); err != nil {
		return nil, errors.NewValidationError("data", "invalid JSON input", err)
	}

	// Create new object with UUID and timestamps
	obj := models.NewObject(data)

	// Extract text content for embedding generation
	text := s.extractText(data)
	if text == "" {
		s.logger.Warn("no text content extracted from object, using empty string for embedding",
			"object_id", obj.ID)
	}

	// Attempt to generate embedding
	embedding, err := s.generator.Generate(ctx, text)
	if err != nil {
		// Log the error but continue with persistence
		s.logger.Error("failed to generate embedding during ingestion",
			"object_id", obj.ID,
			"error", err)

		// Object will be persisted with status="pending" (default from NewObject)
		// Persist object without embedding
		if insertErr := s.repo.Insert(ctx, obj); insertErr != nil {
			return nil, fmt.Errorf("failed to persist object after embedding failure: %w", insertErr)
		}

		s.logger.Info("object persisted with pending embedding status",
			"object_id", obj.ID)

		return obj, nil
	}

	// Set embedding and update status to "ready"
	obj.SetEmbedding(embedding)

	// Persist object with embedding
	if err := s.repo.Insert(ctx, obj); err != nil {
		return nil, fmt.Errorf("failed to persist object: %w", err)
	}

	s.logger.Info("object ingested successfully",
		"object_id", obj.ID,
		"status", obj.EmbeddingStatus)

	return obj, nil
}

// RetryEmbedding regenerates embedding for objects with pending status
func (s *Service) RetryEmbedding(ctx context.Context, objectID uuid.UUID) error {
	// Check context cancellation
	if ctx.Err() != nil {
		return fmt.Errorf("context cancelled before retry: %w", ctx.Err())
	}

	// Retrieve the object
	obj, err := s.repo.GetByID(ctx, objectID)
	if err != nil {
		if errors.IsNotFound(err) {
			return fmt.Errorf("object %s not found: %w", objectID, err)
		}
		return fmt.Errorf("failed to retrieve object: %w", err)
	}

	// Check if object is pending
	if !obj.IsPending() {
		return errors.NewValidationError("embedding_status",
			fmt.Sprintf("object %s is not in pending status (current: %s)", objectID, obj.EmbeddingStatus),
			errors.ErrInvalidStatus)
	}

	// Extract text content for embedding generation
	text := s.extractText(obj.Data)
	if text == "" {
		s.logger.Warn("no text content extracted from object for retry, using empty string",
			"object_id", objectID)
	}

	// Generate embedding
	embedding, err := s.generator.Generate(ctx, text)
	if err != nil {
		s.logger.Error("failed to generate embedding during retry",
			"object_id", objectID,
			"error", err)
		return errors.NewEmbeddingError(text, fmt.Errorf("failed to generate embedding: %w", err))
	}

	// Set embedding and update status to "ready"
	obj.SetEmbedding(embedding)

	// Update object in database
	if err := s.repo.Update(ctx, obj); err != nil {
		return fmt.Errorf("failed to update object: %w", err)
	}

	s.logger.Info("embedding retry successful",
		"object_id", objectID,
		"status", obj.EmbeddingStatus)

	return nil
}

// validateJSON validates the JSON input
func (s *Service) validateJSON(data map[string]interface{}) error {
	if data == nil {
		return errors.NewValidationError("data", "data cannot be nil", nil)
	}

	// Verify it can be marshaled to JSON
	_, err := json.Marshal(data)
	if err != nil {
		return errors.NewValidationError("data", "data is not valid JSON", err)
	}

	return nil
}

// extractText extracts text content from JSON for embedding generation
// Includes field names to provide semantic context (e.g., "name: John Doe")
// This improves search accuracy by preserving the relationship between keys and values
func (s *Service) extractText(data map[string]interface{}) string {
	var texts []string
	s.extractTextRecursive(data, &texts, "")
	return strings.Join(texts, " ")
}

// extractTextRecursive recursively extracts text from nested JSON structures
// Includes field names as context for better semantic matching
func (s *Service) extractTextRecursive(data interface{}, texts *[]string, fieldName string) {
	switch v := data.(type) {
	case string:
		if v != "" {
			// Include field name if available for context
			if fieldName != "" {
				*texts = append(*texts, fmt.Sprintf("%s: %s", fieldName, v))
			} else {
				*texts = append(*texts, v)
			}
		}
	case map[string]interface{}:
		for key, value := range v {
			s.extractTextRecursive(value, texts, key)
		}
	case []interface{}:
		for _, item := range v {
			// For array items, keep the parent field name
			s.extractTextRecursive(item, texts, fieldName)
		}
	case float64, int, int64, bool:
		// Include numeric and boolean values with field names
		if fieldName != "" {
			*texts = append(*texts, fmt.Sprintf("%s: %v", fieldName, v))
		}
	}
}
