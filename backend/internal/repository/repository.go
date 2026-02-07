package repository

import (
	"context"

	"smallworld/internal/errors"
	"smallworld/internal/models"

	"github.com/google/uuid"
)

// ErrNotFound is returned when an object is not found
// Deprecated: Use errors.ErrNotFound instead
var ErrNotFound = errors.ErrNotFound

// SearchResult contains matched objects with similarity scores
type SearchResult struct {
	Object     *models.Object `json:"object"`
	Similarity float64        `json:"similarity"`
}

// Repository handles database operations for objects
type Repository interface {
	// Insert stores a new object in the database
	Insert(ctx context.Context, obj *models.Object) error

	// Update modifies an existing object in the database
	Update(ctx context.Context, obj *models.Object) error

	// GetByID retrieves an object by its UUID
	GetByID(ctx context.Context, id uuid.UUID) (*models.Object, error)

	// VectorSearch performs similarity search using vector embeddings
	// Returns objects ordered by similarity (descending)
	VectorSearch(ctx context.Context, embedding []float32, filters map[string]interface{}, limit int, minSimilarity float64) ([]SearchResult, error)

	// GetPendingEmbeddings retrieves objects with pending embedding status
	GetPendingEmbeddings(ctx context.Context, limit int) ([]*models.Object, error)

	// Close closes the database connection
	Close() error
}
