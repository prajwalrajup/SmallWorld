# Implementation Plan: SmallWorld Semantic Retrieval System

## Overview

This implementation plan breaks down the SmallWorld semantic retrieval system into discrete, incremental coding tasks. Each task builds on previous work, starting with infrastructure setup, then core data models, ingestion, search, and finally integration. Testing tasks are included as optional sub-tasks to enable faster MVP iteration.

## Tasks

- [x] 1. Set up project infrastructure and dependencies
  - Initialize Go module with `go mod init smallworld`
  - Create directory structure: `internal/`, `cmd/`, `test/`, `migrations/`
  - Create Docker Compose file with PostgreSQL + pgvector
  - Create database initialization SQL script with schema and indexes
  - Add `.env.example` file with configuration variables
  - _Requirements: 8.1, 8.2, 8.4, 8.5, 9.1_

- [ ]* 1.1 Verify Docker Compose setup
  - Test that PostgreSQL starts successfully
  - Test that pgvector extension is enabled
  - Test that initialization script creates schema
  - _Requirements: 8.2, 8.4_

- [x] 2. Implement core data models and repository interface
  - Create `internal/models/object.go` with Object struct
  - Create `internal/repository/repository.go` with Repository interface
  - Implement UUID generation helper
  - Implement timestamp management
  - _Requirements: 1.2, 1.3, 1.4, 9.3_

- [ ]* 2.1 Write property test for object metadata invariants
  - **Property 1: Object Metadata Invariants**
  - **Validates: Requirements 1.2, 1.3, 1.4**
  - Generate random JSON objects, verify UUID validity, timestamps, and status values
  - _Requirements: 1.2, 1.3, 1.4_

- [x] 3. Implement PostgreSQL repository
  - Create `internal/repository/postgres.go` implementing Repository interface
  - Implement connection pooling with pgx/v5
  - Implement Insert method with JSONB and vector support
  - Implement GetByID method
  - Implement Update method
  - Implement GetPendingEmbeddings method
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 6.1, 6.2, 6.3_

- [ ]* 3.1 Write unit tests for repository
  - Test Insert with valid object
  - Test GetByID with existing and non-existent IDs
  - Test Update with valid changes
  - Test constraint violations (duplicate UUID)
  - _Requirements: 1.1, 1.2, 1.3_

- [x] 4. Implement embedding generator interface and mock
  - Create `internal/embedding/generator.go` with EmbeddingGenerator interface
  - Create `internal/embedding/mock.go` with mock implementation for testing
  - Mock should generate random vectors of configured dimension
  - Add configuration for embedding dimension
  - _Requirements: 2.2, 2.5_

- [ ]* 4.1 Write property test for embedding dimension consistency
  - **Property 2: Embedding Dimension Consistency**
  - **Validates: Requirements 2.2**
  - Generate random embeddings, verify dimension matches configuration
  - _Requirements: 2.2_

- [x] 5. Implement ingestion service
  - Create `internal/ingestion/service.go` with IngestionService implementation
  - Implement Ingest method: validate JSON, generate UUID, create embedding, persist
  - Implement RetryEmbedding method for pending objects
  - Handle embedding generation failures gracefully (set status to pending)
  - Add JSON validation logic
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 10.1, 10.2, 10.3_

- [ ]* 5.1 Write property test for invalid input rejection
  - **Property 4: Invalid Input Rejection**
  - **Validates: Requirements 3.2**
  - Generate invalid JSON inputs, verify rejection and no persistence
  - _Requirements: 3.2_

- [ ]* 5.2 Write property test for ingestion round trip
  - **Property 5: Ingestion Round Trip**
  - **Validates: Requirements 3.3, 3.4**
  - Generate random valid JSON, ingest and retrieve, verify data equivalence
  - _Requirements: 3.3, 3.4_

- [ ]* 5.3 Write property test for embedding status transition
  - **Property 3: Embedding Status Transition**
  - **Validates: Requirements 2.4**
  - Generate random objects, mock successful embedding, verify status becomes "ready"
  - _Requirements: 2.4_

- [ ]* 5.4 Write property test for embedding failure persistence
  - **Property 9: Embedding Failure Persistence**
  - **Validates: Requirements 10.1, 10.2**
  - Mock embedding failures, verify object persisted with status="pending"
  - _Requirements: 10.1, 10.2_

- [ ]* 5.5 Write property test for embedding retry success
  - **Property 10: Embedding Retry Success**
  - **Validates: Requirements 10.3**
  - Create objects with status="pending", retry embedding, verify status updates to "ready"
  - _Requirements: 10.3_

- [ ]* 5.6 Write unit tests for ingestion service
  - Test valid JSON ingestion with various data types
  - Test empty JSON object handling
  - Test large JSON object handling
  - Test concurrent ingestion requests
  - _Requirements: 3.1, 3.2, 3.3, 3.4_

- [x] 6. Checkpoint - Ensure ingestion tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 7. Implement vector search in repository
  - Implement VectorSearch method in postgres.go
  - Support cosine similarity search with pgvector
  - Support JSONB filters combined with vector search
  - Support minimum similarity threshold filtering
  - Support result limiting
  - Return results ordered by similarity (descending)
  - _Requirements: 4.2, 4.3, 4.5, 5.1, 5.2, 5.3, 5.4, 5.5_

- [ ]* 7.1 Write property test for search results ordering
  - **Property 6: Search Results Ordered by Similarity**
  - **Validates: Requirements 4.3**
  - Generate random objects with embeddings, search, verify descending similarity order
  - _Requirements: 4.3_

- [ ]* 7.2 Write property test for search status filter
  - **Property 7: Search Results Status Filter**
  - **Validates: Requirements 4.5**
  - Generate mix of "pending" and "ready" objects, search, verify all results have status="ready"
  - _Requirements: 4.5_

- [ ]* 7.3 Write property test for combined filter conjunction
  - **Property 8: Combined Filter Conjunction**
  - **Validates: Requirements 5.2**
  - Generate random objects with varied JSONB fields, search with both filters, verify all results match both criteria
  - _Requirements: 5.2_

- [ ]* 7.4 Write unit tests for vector search
  - Test search with empty database
  - Test search with single result
  - Test search with no results (below similarity threshold)
  - Test JSONB filter with nested paths
  - Test pagination edge cases
  - _Requirements: 4.2, 4.3, 4.5, 5.1, 5.2_

- [x] 8. Implement search service
  - Create `internal/search/service.go` with SearchService implementation
  - Implement Search method: convert query to embedding, call VectorSearch, return results
  - Implement GetByID method
  - Handle embedding generation failures for queries
  - Validate search query parameters
  - _Requirements: 4.1, 4.3, 4.4, 5.1, 5.2, 5.4_

- [ ]* 8.1 Write unit tests for search service
  - Test empty query string handling
  - Test query with no results
  - Test query with multiple filters
  - Test invalid filter syntax handling
  - _Requirements: 4.1, 4.3, 5.1, 5.2_

- [ ] 9. Checkpoint - Ensure search tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. Implement configuration management
  - Create `internal/config/config.go` with Config struct
  - Load configuration from environment variables
  - Provide sensible defaults (embedding_dim=1536, max_connections=10, etc.)
  - Validate configuration on startup
  - _Requirements: 2.5, 8.4_

- [ ]* 10.1 Write unit tests for configuration
  - Test loading from environment variables
  - Test default values
  - Test validation of invalid configurations
  - _Requirements: 2.5, 8.4_

- [x] 11. Implement HTTP API handlers
  - Create `internal/api/handler.go` with HTTP handler struct
  - Implement POST /api/v1/ingest endpoint
  - Implement POST /api/v1/search endpoint
  - Implement GET /api/v1/objects/:id endpoint
  - Implement POST /api/v1/retry/:id endpoint
  - Implement GET /health endpoint
  - Add request validation and error handling
  - Add proper HTTP status codes for all responses
  - _Requirements: 9.5, 9.6, 9.7, 9.8, 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

- [ ]* 11.1 Write integration tests for API endpoints
  - Test POST /api/v1/ingest with valid and invalid payloads
  - Test POST /api/v1/search with various query parameters
  - Test GET /api/v1/objects/:id with existing and non-existent IDs
  - Test POST /api/v1/retry/:id with pending and ready objects
  - Test GET /health endpoint
  - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

- [x] 12. Create HTTP server and wire components
  - Create `cmd/smallworld/main.go` with HTTP server setup
  - Initialize database connection pool
  - Initialize repository with connection pool
  - Initialize embedding generator (mock for now)
  - Initialize ingestion service with repository and generator
  - Initialize search service with repository and generator
  - Initialize API handlers with services
  - Set up HTTP router with all endpoints
  - Add graceful shutdown handling
  - Add request logging middleware
  - _Requirements: 9.3, 9.4, 9.5, 9.6, 9.7_

- [ ]* 12.1 Write integration tests for full system
  - Test Docker Compose startup and initialization
  - Test end-to-end HTTP API flow (ingest → search)
  - Test connection pool behavior
  - Test graceful shutdown
  - _Requirements: 8.1, 8.2, 9.4_

- [x] 13. Add error handling and logging
  - Implement structured logging with slog
  - Add retry logic with exponential backoff for database operations
  - Add proper error wrapping and context
  - Add error handling for all edge cases in design document
  - _Requirements: 9.4, 10.5_

- [ ]* 13.1 Write unit tests for error handling
  - Test database connection failures with retry
  - Test transaction rollback on errors
  - Test constraint violation handling
  - Test connection pool exhaustion
  - _Requirements: 9.4_

- [x] 14. Final checkpoint - Ensure all tests pass
  - Run all unit tests
  - Run all property tests (100 iterations minimum)
  - Run all integration tests
  - Verify Docker Compose setup works end-to-end
  - Ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties (minimum 100 iterations)
- Unit tests validate specific examples and edge cases
- The mock embedding generator enables testing without external API dependencies
- Integration tests use testcontainers-go for isolated PostgreSQL instances
- HTTP API uses standard REST conventions with JSON payloads
- All endpoints return appropriate HTTP status codes
