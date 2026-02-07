# Design Document: SmallWorld Semantic Retrieval System

## Overview

SmallWorld is a local-only semantic retrieval system built on PostgreSQL with pgvector for vector similarity search. The architecture prioritizes simplicity, strong consistency, and evolutionary design that enables future scaling without fundamental changes.

The system consists of three main components:
1. **Object Store** - PostgreSQL database with pgvector extension
2. **Ingestion Service** - Accepts and persists JSON objects with embeddings
3. **Search Service** - Performs semantic and structured queries

All components run on a single local machine with PostgreSQL as the single source of truth.

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      SmallWorld                         │
│                                                         │
│  ┌──────────────────┐         ┌──────────────────┐    │
│  │  Ingestion       │         │  Search          │    │
│  │  Service         │         │  Service         │    │
│  │                  │         │                  │    │
│  │  - Validate JSON │         │  - Query to Vec  │    │
│  │  - Generate UUID │         │  - Vector Search │    │
│  │  - Create Embed  │         │  - JSON Filter   │    │
│  │  - Persist       │         │  - Retrieve Obj  │    │
│  └────────┬─────────┘         └────────┬─────────┘    │
│           │                            │              │
│           └────────────┬───────────────┘              │
│                        │                              │
│                        ▼                              │
│           ┌────────────────────────┐                  │
│           │   PostgreSQL + pgvector│                  │
│           │                        │                  │
│           │  ┌──────────────────┐  │                  │
│           │  │  objects table   │  │                  │
│           │  │  - id (UUID)     │  │                  │
│           │  │  - data (JSONB)  │  │                  │
│           │  │  - embedding     │  │                  │
│           │  │  - status        │  │                  │
│           │  │  - timestamps    │  │                  │
│           │  └──────────────────┘  │                  │
│           └────────────────────────┘                  │
└─────────────────────────────────────────────────────────┘
```

### Component Responsibilities

**Ingestion Service:**
- Validates incoming JSON objects
- Generates UUIDs for new objects
- Extracts text content for embedding generation
- Generates vector embeddings
- Persists objects to PostgreSQL
- Updates embedding status
- Designed as replaceable component for future async processing

**Search Service:**
- Converts query text to vector embeddings
- Executes vector similarity searches using pgvector
- Applies structured JSONB filters
- Combines semantic and structured queries
- Returns full JSON objects with metadata

**PostgreSQL + pgvector:**
- Single source of truth for all data
- Stores JSON objects as JSONB
- Stores vector embeddings using pgvector VECTOR type
- Provides ACID guarantees
- Enables combined semantic and structured queries

## Components and Interfaces

### Database Schema

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE objects (
    id UUID PRIMARY KEY,
    data JSONB NOT NULL,
    embedding VECTOR(1536),  -- Configurable dimension
    embedding_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_status CHECK (embedding_status IN ('pending', 'ready'))
);

CREATE INDEX idx_embedding ON objects USING ivfflat (embedding vector_cosine_ops);
CREATE INDEX idx_embedding_status ON objects (embedding_status);
CREATE INDEX idx_data_gin ON objects USING GIN (data);
CREATE INDEX idx_created_at ON objects (created_at);
```

### Go Interfaces

**HTTP API Handlers:**

```go
package api

import (
    "net/http"
)

// Handler provides HTTP endpoints for SmallWorld
type Handler struct {
    ingestionService *ingestion.IngestionService
    searchService    *search.SearchService
}

// IngestRequest represents the payload for POST /api/v1/ingest
type IngestRequest struct {
    Data map[string]interface{} `json:"data"`
}

// IngestResponse represents the response from ingestion
type IngestResponse struct {
    ID              string                 `json:"id"`
    Data            map[string]interface{} `json:"data"`
    EmbeddingStatus string                 `json:"embedding_status"`
    CreatedAt       string                 `json:"created_at"`
}

// SearchRequest represents the payload for POST /api/v1/search
type SearchRequest struct {
    Query         string                 `json:"query"`
    Filters       map[string]interface{} `json:"filters,omitempty"`
    Limit         int                    `json:"limit,omitempty"`
    MinSimilarity float64                `json:"min_similarity,omitempty"`
}

// SearchResponse represents search results
type SearchResponse struct {
    Results []SearchResultItem `json:"results"`
    Count   int                `json:"count"`
}

type SearchResultItem struct {
    ID         string                 `json:"id"`
    Data       map[string]interface{} `json:"data"`
    Similarity float64                `json:"similarity"`
}

// ErrorResponse represents API error responses
type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
}
```

**Ingestion Service Interface:**

```go
package ingestion

import (
    "context"
    "github.com/google/uuid"
)

// Object represents a stored JSON object with metadata
type Object struct {
    ID              uuid.UUID
    Data            map[string]interface{}
    Embedding       []float32
    EmbeddingStatus string
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

// IngestionService handles object ingestion
type IngestionService interface {
    // Ingest accepts a JSON object, generates embedding, and persists to DB
    Ingest(ctx context.Context, data map[string]interface{}) (*Object, error)
    
    // RetryEmbedding regenerates embedding for objects with pending status
    RetryEmbedding(ctx context.Context, objectID uuid.UUID) error
}

// EmbeddingGenerator creates vector embeddings from text
type EmbeddingGenerator interface {
    // Generate creates a vector embedding from text content
    Generate(ctx context.Context, text string) ([]float32, error)
}
```

**Search Service Interface:**

```go
package search

import (
    "context"
    "github.com/google/uuid"
)

// SearchQuery defines search parameters
type SearchQuery struct {
    QueryText      string
    Filters        map[string]interface{} // JSONB field filters
    Limit          int
    MinSimilarity  float64
}

// SearchResult contains matched objects with similarity scores
type SearchResult struct {
    Object     *Object
    Similarity float64
}

// SearchService handles semantic and structured queries
type SearchService interface {
    // Search performs semantic search with optional structured filters
    Search(ctx context.Context, query SearchQuery) ([]SearchResult, error)
    
    // GetByID retrieves an object by UUID
    GetByID(ctx context.Context, id uuid.UUID) (*Object, error)
}
```

**Repository Interface:**

```go
package repository

import (
    "context"
    "github.com/google/uuid"
)

// Repository handles database operations
type Repository interface {
    // Insert stores a new object
    Insert(ctx context.Context, obj *Object) error
    
    // Update modifies an existing object
    Update(ctx context.Context, obj *Object) error
    
    // GetByID retrieves an object by UUID
    GetByID(ctx context.Context, id uuid.UUID) (*Object, error)
    
    // VectorSearch performs similarity search
    VectorSearch(ctx context.Context, embedding []float32, filters map[string]interface{}, limit int) ([]SearchResult, error)
    
    // GetPendingEmbeddings retrieves objects with pending embedding status
    GetPendingEmbeddings(ctx context.Context, limit int) ([]*Object, error)
}
```

## Data Models

### Object Model

The core data model is the `Object` struct representing stored JSON data:

```go
type Object struct {
    ID              uuid.UUID              // Application-generated UUID
    Data            map[string]interface{} // Arbitrary JSON structure
    Embedding       []float32              // Vector embedding (e.g., 1536 dimensions)
    EmbeddingStatus string                 // "pending" or "ready"
    CreatedAt       time.Time              // Creation timestamp
    UpdatedAt       time.Time              // Last update timestamp
}
```

**Field Constraints:**
- `ID`: Must be valid UUID v4
- `Data`: Must be valid JSON, no size limit enforced at application level
- `Embedding`: Fixed-length float32 array, dimension configurable (default 1536)
- `EmbeddingStatus`: Must be "pending" or "ready"
- Timestamps: Automatically managed by database

### Embedding Model

Embeddings are represented as float32 slices:

```go
type Embedding []float32
```

**Properties:**
- Fixed length determined by embedding model (e.g., OpenAI ada-002 = 1536)
- Normalized for cosine similarity
- Stored using pgvector's VECTOR type

### Search Query Model

```go
type SearchQuery struct {
    QueryText      string                 // Text to convert to embedding
    Filters        map[string]interface{} // JSONB path filters
    Limit          int                    // Max results (default 10)
    MinSimilarity  float64                // Minimum similarity threshold (0-1)
}
```

## Ingestion Flow

### Synchronous Ingestion (MVP)

```
1. Client → IngestionService.Ingest(jsonData)
2. Validate JSON structure
3. Generate UUID
4. Extract text from JSON for embedding
5. EmbeddingGenerator.Generate(text) → embedding vector
6. Create Object with status="ready"
7. Repository.Insert(object)
8. Return Object to client
```

### Error Handling in Ingestion

```
1. Client → IngestionService.Ingest(jsonData)
2. Validate JSON structure
3. Generate UUID
4. Extract text from JSON for embedding
5. EmbeddingGenerator.Generate(text) → ERROR
6. Create Object with status="pending", embedding=nil
7. Repository.Insert(object)
8. Log error with object ID
9. Return Object to client (with pending status)
```

### Future Async Ingestion (No Schema Changes)

```
1. Client → IngestionService.Ingest(jsonData)
2. Validate JSON structure
3. Generate UUID
4. Create Object with status="pending", embedding=nil
5. Repository.Insert(object)
6. Enqueue embedding job with object ID
7. Return Object to client immediately

Background Worker:
8. Dequeue embedding job
9. Retrieve object by ID
10. Generate embedding
11. Update object with embedding and status="ready"
```

## Search Flow

### Semantic Search

```
1. Client → SearchService.Search(query)
2. EmbeddingGenerator.Generate(query.QueryText) → query embedding
3. Repository.VectorSearch(embedding, filters, limit)
4. PostgreSQL executes:
   - Vector similarity using pgvector (cosine distance)
   - JSONB filters if provided
   - Limit results
5. Return SearchResult[] with similarity scores
```

### Combined Semantic + Structured Search

```sql
SELECT 
    id, data, embedding, embedding_status, created_at, updated_at,
    1 - (embedding <=> $1::vector) AS similarity
FROM objects
WHERE 
    embedding_status = 'ready'
    AND data @> $2::jsonb  -- Structured filter
    AND 1 - (embedding <=> $1::vector) >= $3  -- Min similarity
ORDER BY embedding <=> $1::vector
LIMIT $4;
```

## Configuration

### HTTP API Endpoints

**POST /api/v1/ingest**
- Accepts JSON object in request body
- Returns created object with ID and status
- Status codes: 201 Created, 400 Bad Request, 500 Internal Server Error

**POST /api/v1/search**
- Accepts search query and optional filters
- Returns array of matching objects with similarity scores
- Status codes: 200 OK, 400 Bad Request, 500 Internal Server Error

**GET /api/v1/objects/:id**
- Retrieves object by UUID
- Returns full object with metadata
- Status codes: 200 OK, 404 Not Found, 500 Internal Server Error

**POST /api/v1/retry/:id**
- Retries embedding generation for object with pending status
- Returns updated object
- Status codes: 200 OK, 404 Not Found, 409 Conflict (if already ready), 500 Internal Server Error

**GET /health**
- Health check endpoint
- Returns service status and database connectivity
- Status codes: 200 OK, 503 Service Unavailable

### Environment Variables

```go
type Config struct {
    // Server
    ServerPort       string // HTTP server port (default: "8080")
    ServerHost       string // HTTP server host (default: "0.0.0.0")
    
    // Database
    DatabaseURL      string // PostgreSQL connection string
    MaxConnections   int    // Connection pool size (default: 10)
    
    // Embedding
    EmbeddingDim     int    // Vector dimension (default: 1536)
    EmbeddingModel   string // Model identifier (default: "text-embedding-ada-002")
    
    // Search
    DefaultLimit     int     // Default search result limit (default: 10)
    MinSimilarity    float64 // Default minimum similarity (default: 0.7)
    
    // Ingestion
    MaxJSONSize      int64   // Max JSON size in bytes (default: 10MB)
}
```

### Docker Compose Configuration

```yaml
version: '3.8'

services:
  postgres:
    image: pgvector/pgvector:pg16
    environment:
      POSTGRES_DB: smallworld
      POSTGRES_USER: smallworld
      POSTGRES_PASSWORD: smallworld
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U smallworld"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  postgres_data:
```


## Correctness Properties

A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.

### Property 1: Object Metadata Invariants

*For any* object stored in the database, it must have a valid UUID v4 identifier, valid created_at and updated_at timestamps, and an embedding_status of either "pending" or "ready".

**Validates: Requirements 1.2, 1.3, 1.4**

### Property 2: Embedding Dimension Consistency

*For any* embedding stored in the database, its dimension must equal the configured embedding dimension (e.g., 1536).

**Validates: Requirements 2.2**

### Property 3: Embedding Status Transition

*For any* object where an embedding is successfully generated, the embedding_status must be updated to "ready".

**Validates: Requirements 2.4**

### Property 4: Invalid Input Rejection

*For any* invalid JSON input to the ingestion endpoint, the system must reject it with an appropriate error and not persist any data.

**Validates: Requirements 3.2**

### Property 5: Ingestion Round Trip

*For any* valid JSON object ingested into the system, retrieving it by its ID must return an equivalent object with the same data content.

**Validates: Requirements 3.3, 3.4**

### Property 6: Search Results Ordered by Similarity

*For any* search query, the returned results must be ordered by similarity score in descending order (most similar first).

**Validates: Requirements 4.3**

### Property 7: Search Results Status Filter

*For any* search query, all returned results must have embedding_status equal to "ready".

**Validates: Requirements 4.5**

### Property 8: Combined Filter Conjunction

*For any* search query with both semantic similarity and structured JSONB filters, all returned results must satisfy both the minimum similarity threshold AND match the JSONB filter criteria.

**Validates: Requirements 5.2**

### Property 9: Embedding Failure Persistence

*For any* object where embedding generation fails, the object must still be persisted to the database with embedding_status set to "pending".

**Validates: Requirements 10.1, 10.2**

### Property 10: Embedding Retry Success

*For any* object with embedding_status "pending", successfully retrying embedding generation must update the status to "ready" and store the embedding.

**Validates: Requirements 10.3**

## Error Handling

### Ingestion Errors

**Invalid JSON Input:**
- Validate JSON structure before processing
- Return 400 Bad Request with descriptive error message
- Do not persist invalid data

**Embedding Generation Failure:**
- Persist object with status="pending"
- Log error with object ID and error details
- Return object to client with pending status
- Enable retry via RetryEmbedding method

**Database Connection Errors:**
- Retry with exponential backoff (3 attempts)
- Return 503 Service Unavailable if all retries fail
- Log connection errors with context

**UUID Generation Failure:**
- Should never fail with crypto/rand
- If it does, return 500 Internal Server Error
- Log critical error

### Search Errors

**Embedding Generation Failure for Query:**
- Return 500 Internal Server Error
- Log error with query text
- Provide user-friendly error message

**Database Query Errors:**
- Retry with exponential backoff (3 attempts)
- Return 503 Service Unavailable if all retries fail
- Log query errors with parameters

**Invalid Filter Syntax:**
- Validate JSONB filter syntax before query
- Return 400 Bad Request with descriptive error
- Provide examples of valid filter syntax

**No Results Found:**
- Return empty array (not an error)
- Include metadata about query parameters

### Repository Errors

**Connection Pool Exhaustion:**
- Block until connection available (with timeout)
- Return 503 Service Unavailable if timeout exceeded
- Log pool exhaustion events

**Transaction Failures:**
- Rollback transaction automatically
- Retry idempotent operations
- Return appropriate error to caller

**Constraint Violations:**
- Catch unique constraint violations
- Return 409 Conflict for duplicate IDs
- Log constraint violation details

## Testing Strategy

SmallWorld will use a dual testing approach combining unit tests and property-based tests to ensure comprehensive correctness validation.

### Property-Based Testing

Property-based testing validates universal properties across many randomly generated inputs. We will use the **gopter** library for Go property-based testing.

**Configuration:**
- Minimum 100 iterations per property test
- Each test must reference its design document property
- Tag format: `// Feature: semantic-retrieval-system, Property N: [property text]`

**Property Test Coverage:**

1. **Property 1: Object Metadata Invariants**
   - Generate random JSON objects
   - Ingest and retrieve
   - Verify UUID validity, timestamp presence, and status values

2. **Property 2: Embedding Dimension Consistency**
   - Generate random embeddings
   - Store and retrieve
   - Verify all have configured dimension

3. **Property 3: Embedding Status Transition**
   - Generate random objects
   - Mock successful embedding generation
   - Verify status transitions to "ready"

4. **Property 4: Invalid Input Rejection**
   - Generate invalid JSON inputs (malformed, null, empty)
   - Attempt ingestion
   - Verify rejection and no persistence

5. **Property 5: Ingestion Round Trip**
   - Generate random valid JSON objects
   - Ingest and retrieve by ID
   - Verify data equivalence

6. **Property 6: Search Results Ordered by Similarity**
   - Generate random objects with embeddings
   - Perform search
   - Verify descending similarity order

7. **Property 7: Search Results Status Filter**
   - Generate mix of "pending" and "ready" objects
   - Perform search
   - Verify all results have status="ready"

8. **Property 8: Combined Filter Conjunction**
   - Generate random objects with varied JSONB fields
   - Search with both semantic and structured filters
   - Verify all results match both criteria

9. **Property 9: Embedding Failure Persistence**
   - Mock embedding generation failures
   - Attempt ingestion
   - Verify object persisted with status="pending"

10. **Property 10: Embedding Retry Success**
    - Create objects with status="pending"
    - Retry embedding generation
    - Verify status updates to "ready"

### Unit Testing

Unit tests validate specific examples, edge cases, and integration points.

**Unit Test Coverage:**

**Ingestion Service:**
- Valid JSON ingestion with various data types
- Empty JSON object handling
- Large JSON object handling (near size limit)
- Concurrent ingestion requests
- Database connection failure handling

**Search Service:**
- Empty query string handling
- Query with no results
- Query with exact match
- Query with multiple filters
- Pagination edge cases (limit=0, limit=1, limit=max)

**Repository:**
- Insert duplicate UUID (should fail)
- Update non-existent object (should fail)
- Vector search with empty database
- Vector search with single result
- JSONB filter with nested paths

**Embedding Generator:**
- Empty text input
- Very long text input
- Special characters and Unicode
- Null or whitespace-only input

**Integration Tests:**
- End-to-end ingestion and search flow
- Docker Compose startup and initialization
- Database migration execution
- Connection pool behavior under load

### Test Organization

```
smallworld/
├── internal/
│   ├── ingestion/
│   │   ├── service.go
│   │   ├── service_test.go          # Unit tests
│   │   └── service_property_test.go # Property tests
│   ├── search/
│   │   ├── service.go
│   │   ├── service_test.go
│   │   └── service_property_test.go
│   └── repository/
│       ├── postgres.go
│       ├── postgres_test.go
│       └── postgres_property_test.go
└── test/
    └── integration/
        └── e2e_test.go
```

### Testing Dependencies

- **gopter**: Property-based testing framework
- **testcontainers-go**: Docker containers for integration tests
- **pgx/v5**: PostgreSQL driver with pgvector support
- **testify**: Assertion library for unit tests

### Continuous Testing

- Run unit tests on every commit
- Run property tests on every commit (100 iterations minimum)
- Run integration tests on pull requests
- Generate coverage reports (target: 80% coverage)
- Fail builds on test failures
