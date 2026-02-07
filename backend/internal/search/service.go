package search

import (
	"context"
	"fmt"
	"log/slog"

	"smallworld/internal/embedding"
	"smallworld/internal/errors"
	"smallworld/internal/models"
	"smallworld/internal/repository"

	"github.com/google/uuid"
)

// SearchQuery defines search parameters
type SearchQuery struct {
	QueryText     string                 // Text to convert to embedding
	Filters       map[string]interface{} // JSONB path filters
	Limit         int                    // Max results (default 10)
	MinSimilarity float64                // Minimum similarity threshold (0-1)
}

// Service handles semantic and structured queries
type Service struct {
	repo      repository.Repository
	generator embedding.Generator
	logger    *slog.Logger
}

// NewService creates a new search service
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

// Search performs semantic search with optional structured filters
// Converts query text to embedding and performs vector similarity search
func (s *Service) Search(ctx context.Context, query SearchQuery) ([]repository.SearchResult, error) {
	// Check context cancellation
	if ctx.Err() != nil {
		return nil, fmt.Errorf("context cancelled before search: %w", ctx.Err())
	}

	// Validate search query parameters
	if err := s.validateQuery(query); err != nil {
		return nil, err
	}

	// Apply defaults
	if query.Limit <= 0 {
		query.Limit = 10
	}
	if query.MinSimilarity == 0 {
		query.MinSimilarity = 0.0 // Default to no minimum threshold
	}

	// Convert query text to embedding
	embedding, err := s.generator.Generate(ctx, query.QueryText)
	if err != nil {
		s.logger.Error("failed to generate embedding for search query",
			"query", query.QueryText,
			"error", err)
		return nil, errors.NewEmbeddingError(query.QueryText, fmt.Errorf("failed to generate embedding for query: %w", err))
	}

	// Perform vector search with filters
	results, err := s.repo.VectorSearch(ctx, embedding, query.Filters, query.Limit, query.MinSimilarity)
	if err != nil {
		s.logger.Error("vector search failed",
			"query", query.QueryText,
			"error", err)
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	s.logger.Info("search completed",
		"query", query.QueryText,
		"results_count", len(results),
		"limit", query.Limit)

	return results, nil
}

// GetByID retrieves an object by UUID
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*models.Object, error) {
	// Check context cancellation
	if ctx.Err() != nil {
		return nil, fmt.Errorf("context cancelled before retrieval: %w", ctx.Err())
	}

	obj, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.IsNotFound(err) {
			s.logger.Debug("object not found",
				"object_id", id)
			return nil, err
		}
		s.logger.Error("failed to retrieve object by ID",
			"object_id", id,
			"error", err)
		return nil, fmt.Errorf("failed to retrieve object: %w", err)
	}

	s.logger.Info("object retrieved successfully",
		"object_id", id)

	return obj, nil
}

// validateQuery validates search query parameters
func (s *Service) validateQuery(query SearchQuery) error {
	if query.QueryText == "" {
		return errors.NewValidationError("query_text", "query text cannot be empty", nil)
	}

	if query.Limit < 0 {
		return errors.NewValidationError("limit", "limit cannot be negative", nil)
	}

	if query.MinSimilarity < 0 || query.MinSimilarity > 1 {
		return errors.NewValidationError("min_similarity", "min similarity must be between 0 and 1", nil)
	}

	return nil
}
