package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"smallworld/internal/errors"
	"smallworld/internal/models"
	"smallworld/internal/retry"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository implements Repository interface using PostgreSQL with pgvector
type PostgresRepository struct {
	pool        *pgxpool.Pool
	logger      *slog.Logger
	retryConfig retry.Config
}

// NewPostgresRepository creates a new PostgreSQL repository with connection pooling
func NewPostgresRepository(ctx context.Context, connString string) (*PostgresRepository, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.NewDatabaseError("parse_config", fmt.Errorf("failed to parse connection string: %w", err))
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, errors.NewDatabaseError("create_pool", fmt.Errorf("failed to create connection pool: %w", err))
	}

	// Test the connection with retry
	retryConfig := retry.DefaultConfig()
	logger := slog.Default()
	
	err = retry.Do(ctx, retryConfig, logger, "database_ping", func(ctx context.Context) error {
		return pool.Ping(ctx)
	})
	
	if err != nil {
		pool.Close()
		return nil, errors.NewDatabaseError("ping", fmt.Errorf("failed to ping database after retries: %w", err))
	}

	return &PostgresRepository{
		pool:        pool,
		logger:      logger,
		retryConfig: retryConfig,
	}, nil
}

// NewPostgresRepositoryWithPool creates a new PostgreSQL repository with an existing connection pool
func NewPostgresRepositoryWithPool(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool:        pool,
		logger:      slog.Default(),
		retryConfig: retry.DefaultConfig(),
	}
}

// Insert stores a new object in the database
func (r *PostgresRepository) Insert(ctx context.Context, obj *models.Object) error {
	// Convert data map to JSONB
	dataJSON, err := json.Marshal(obj.Data)
	if err != nil {
		return errors.NewValidationError("data", "failed to marshal to JSON", err)
	}

	// Convert embedding to pgvector format string
	var embeddingStr *string
	if obj.Embedding != nil {
		str := formatEmbedding(obj.Embedding)
		embeddingStr = &str
	}

	query := `
		INSERT INTO objects (id, data, embedding, embedding_status, created_at, updated_at)
		VALUES ($1, $2, $3::vector, $4, $5, $6)
	`

	// Execute with retry logic
	err = retry.Do(ctx, r.retryConfig, r.logger, "insert_object", func(ctx context.Context) error {
		_, execErr := r.pool.Exec(ctx, query,
			obj.ID,
			dataJSON,
			embeddingStr,
			obj.EmbeddingStatus,
			obj.CreatedAt,
			obj.UpdatedAt,
		)
		return execErr
	})

	if err != nil {
		// Check for constraint violations (don't retry these)
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return errors.NewDatabaseError("insert", fmt.Errorf("object with id %s already exists: %w", obj.ID, err))
		}
		return errors.NewDatabaseError("insert", fmt.Errorf("failed to insert object: %w", err))
	}

	r.logger.Debug("object inserted successfully", "object_id", obj.ID)
	return nil
}

// Update modifies an existing object in the database
func (r *PostgresRepository) Update(ctx context.Context, obj *models.Object) error {
	// Convert data map to JSONB
	dataJSON, err := json.Marshal(obj.Data)
	if err != nil {
		return errors.NewValidationError("data", "failed to marshal to JSON", err)
	}

	// Convert embedding to pgvector format string
	var embeddingStr *string
	if obj.Embedding != nil {
		str := formatEmbedding(obj.Embedding)
		embeddingStr = &str
	}

	query := `
		UPDATE objects
		SET data = $2, embedding = $3::vector, embedding_status = $4, updated_at = $5
		WHERE id = $1
	`

	// Execute with retry logic
	var rowsAffected int64
	err = retry.Do(ctx, r.retryConfig, r.logger, "update_object", func(ctx context.Context) error {
		result, execErr := r.pool.Exec(ctx, query,
			obj.ID,
			dataJSON,
			embeddingStr,
			obj.EmbeddingStatus,
			obj.UpdatedAt,
		)
		if execErr != nil {
			return execErr
		}
		rowsAffected = result.RowsAffected()
		return nil
	})

	if err != nil {
		return errors.NewDatabaseError("update", fmt.Errorf("failed to update object: %w", err))
	}

	if rowsAffected == 0 {
		return errors.NewDatabaseError("update", fmt.Errorf("object with id %s not found: %w", obj.ID, errors.ErrNotFound))
	}

	r.logger.Debug("object updated successfully", "object_id", obj.ID)
	return nil
}

// GetByID retrieves an object by its UUID
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Object, error) {
	query := `
		SELECT id, data, embedding, embedding_status, created_at, updated_at
		FROM objects
		WHERE id = $1
	`

	var obj models.Object
	var dataJSON []byte
	var embeddingStr *string

	// Execute with retry logic
	err := retry.Do(ctx, r.retryConfig, r.logger, "get_by_id", func(ctx context.Context) error {
		return r.pool.QueryRow(ctx, query, id).Scan(
			&obj.ID,
			&dataJSON,
			&embeddingStr,
			&obj.EmbeddingStatus,
			&obj.CreatedAt,
			&obj.UpdatedAt,
		)
	})

	if err != nil {
		if err == pgx.ErrNoRows || strings.Contains(err.Error(), "no rows") {
			return nil, errors.ErrNotFound
		}
		return nil, errors.NewDatabaseError("get_by_id", fmt.Errorf("failed to get object: %w", err))
	}

	// Parse embedding from string if present
	if embeddingStr != nil {
		embedding, err := parseEmbedding(*embeddingStr)
		if err != nil {
			return nil, errors.NewDatabaseError("parse_embedding", fmt.Errorf("failed to parse embedding: %w", err))
		}
		obj.Embedding = embedding
	}

	// Unmarshal JSONB data
	if err := json.Unmarshal(dataJSON, &obj.Data); err != nil {
		return nil, errors.NewDatabaseError("unmarshal_data", fmt.Errorf("failed to unmarshal data: %w", err))
	}

	r.logger.Debug("object retrieved successfully", "object_id", id)
	return &obj, nil
}

// VectorSearch performs similarity search using vector embeddings
func (r *PostgresRepository) VectorSearch(ctx context.Context, embedding []float32, filters map[string]interface{}, limit int, minSimilarity float64) ([]SearchResult, error) {
	// Validate inputs
	if len(embedding) == 0 {
		return nil, errors.NewValidationError("embedding", "embedding cannot be empty", nil)
	}
	if limit <= 0 {
		return nil, errors.NewValidationError("limit", "limit must be positive", nil)
	}

	// Convert embedding to pgvector format string
	embeddingStr := formatEmbedding(embedding)

	// Build the base query
	query := `
		SELECT 
			id, data, embedding, embedding_status, created_at, updated_at,
			1 - (embedding <=> $1::vector) AS similarity
		FROM objects
		WHERE embedding_status = 'ready'
			AND embedding IS NOT NULL
	`

	args := []interface{}{embeddingStr}
	argIndex := 2

	// Add JSONB filter if provided
	if len(filters) > 0 {
		filterJSON, err := json.Marshal(filters)
		if err != nil {
			return nil, errors.NewValidationError("filters", "failed to marshal filters", err)
		}
		query += fmt.Sprintf(" AND data @> $%d::jsonb", argIndex)
		args = append(args, filterJSON)
		argIndex++
	}

	// Add minimum similarity filter
	if minSimilarity > 0 {
		query += fmt.Sprintf(" AND 1 - (embedding <=> $1::vector) >= $%d", argIndex)
		args = append(args, minSimilarity)
		argIndex++
	}

	// Order by similarity (descending) and limit
	query += " ORDER BY embedding <=> $1::vector"
	query += fmt.Sprintf(" LIMIT $%d", argIndex)
	args = append(args, limit)

	// Execute with retry logic
	var results []SearchResult
	err := retry.Do(ctx, r.retryConfig, r.logger, "vector_search", func(ctx context.Context) error {
		rows, queryErr := r.pool.Query(ctx, query, args...)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		results = nil // Reset results on retry
		for rows.Next() {
			var obj models.Object
			var dataJSON []byte
			var embeddingStr *string
			var similarity float64

			err := rows.Scan(
				&obj.ID,
				&dataJSON,
				&embeddingStr,
				&obj.EmbeddingStatus,
				&obj.CreatedAt,
				&obj.UpdatedAt,
				&similarity,
			)
			if err != nil {
				return fmt.Errorf("failed to scan row: %w", err)
			}

			// Parse embedding from string if present
			if embeddingStr != nil {
				embedding, err := parseEmbedding(*embeddingStr)
				if err != nil {
					return fmt.Errorf("failed to parse embedding: %w", err)
				}
				obj.Embedding = embedding
			}

			// Unmarshal JSONB data
			if err := json.Unmarshal(dataJSON, &obj.Data); err != nil {
				return fmt.Errorf("failed to unmarshal data: %w", err)
			}

			results = append(results, SearchResult{
				Object:     &obj,
				Similarity: similarity,
			})
		}

		return rows.Err()
	})

	if err != nil {
		return nil, errors.NewDatabaseError("vector_search", fmt.Errorf("failed to execute vector search: %w", err))
	}

	r.logger.Debug("vector search completed", "results_count", len(results), "limit", limit)
	return results, nil
}

// GetPendingEmbeddings retrieves objects with pending embedding status
func (r *PostgresRepository) GetPendingEmbeddings(ctx context.Context, limit int) ([]*models.Object, error) {
	if limit <= 0 {
		return nil, errors.NewValidationError("limit", "limit must be positive", nil)
	}

	query := `
		SELECT id, data, embedding, embedding_status, created_at, updated_at
		FROM objects
		WHERE embedding_status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1
	`

	// Execute with retry logic
	var objects []*models.Object
	err := retry.Do(ctx, r.retryConfig, r.logger, "get_pending_embeddings", func(ctx context.Context) error {
		rows, queryErr := r.pool.Query(ctx, query, limit)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		objects = nil // Reset objects on retry
		for rows.Next() {
			var obj models.Object
			var dataJSON []byte
			var embeddingStr *string

			err := rows.Scan(
				&obj.ID,
				&dataJSON,
				&embeddingStr,
				&obj.EmbeddingStatus,
				&obj.CreatedAt,
				&obj.UpdatedAt,
			)
			if err != nil {
				return fmt.Errorf("failed to scan row: %w", err)
			}

			// Parse embedding from string if present
			if embeddingStr != nil {
				embedding, err := parseEmbedding(*embeddingStr)
				if err != nil {
					return fmt.Errorf("failed to parse embedding: %w", err)
				}
				obj.Embedding = embedding
			}

			// Unmarshal JSONB data
			if err := json.Unmarshal(dataJSON, &obj.Data); err != nil {
				return fmt.Errorf("failed to unmarshal data: %w", err)
			}

			objects = append(objects, &obj)
		}

		return rows.Err()
	})

	if err != nil {
		return nil, errors.NewDatabaseError("get_pending_embeddings", fmt.Errorf("failed to get pending embeddings: %w", err))
	}

	r.logger.Debug("pending embeddings retrieved", "count", len(objects), "limit", limit)
	return objects, nil
}

// Close closes the database connection pool
func (r *PostgresRepository) Close() error {
	r.pool.Close()
	return nil
}

// formatEmbedding converts a float32 slice to pgvector format string
// Format: [val1,val2,val3,...]
func formatEmbedding(embedding []float32) string {
	if len(embedding) == 0 {
		return "[]"
	}

	var builder strings.Builder
	builder.WriteString("[")
	for i, val := range embedding {
		if i > 0 {
			builder.WriteString(",")
		}
		builder.WriteString(fmt.Sprintf("%v", val))
	}
	builder.WriteString("]")
	return builder.String()
}

// parseEmbedding parses a pgvector format string to float32 slice
// Format: [val1,val2,val3,...]
func parseEmbedding(s string) ([]float32, error) {
	// Remove brackets
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	
	if s == "" {
		return []float32{}, nil
	}

	// Split by comma
	parts := strings.Split(s, ",")
	embedding := make([]float32, len(parts))
	
	for i, part := range parts {
		var val float32
		_, err := fmt.Sscanf(strings.TrimSpace(part), "%f", &val)
		if err != nil {
			return nil, fmt.Errorf("failed to parse float at index %d: %w", i, err)
		}
		embedding[i] = val
	}
	
	return embedding, nil
}
