# Requirements Document

## Introduction

SmallWorld is a local-only semantic retrieval system that stores structured JSON objects in PostgreSQL and supports meaning-based search using vector embeddings via pgvector. The system prioritizes simplicity, local execution, and evolutionary architecture that can scale from synchronous MVP to asynchronous processing without fundamental redesign.

## Glossary

- **SmallWorld**: The semantic retrieval application
- **System**: Refers to SmallWorld
- **PostgreSQL**: The relational database serving as the single source of truth
- **pgvector**: PostgreSQL extension providing vector similarity search capabilities
- **JSON_Object**: Structured data stored in JSONB format
- **Embedding**: Fixed-length numerical vector representation of text for semantic search
- **Ingestion_Service**: Component responsible for accepting and persisting JSON objects
- **Search_Service**: Component responsible for semantic and structured queries
- **Object_Store**: PostgreSQL table containing JSON objects, embeddings, and metadata

## Requirements

### Requirement 1: Store JSON Objects with Metadata

**User Story:** As a developer, I want to store structured JSON objects with metadata, so that I can persist and retrieve application data.

#### Acceptance Criteria

1. THE System SHALL store JSON objects using PostgreSQL JSONB data type
2. WHEN an object is stored, THE System SHALL generate a UUID identifier using application code
3. WHEN an object is stored, THE System SHALL record created_at and updated_at timestamps
4. THE System SHALL store embedding_status for each object with values: pending or ready
5. THE System SHALL persist all object data in a single PostgreSQL table

### Requirement 2: Generate and Store Vector Embeddings

**User Story:** As a developer, I want to generate vector embeddings for text content, so that I can enable semantic search capabilities.

#### Acceptance Criteria

1. WHEN a JSON object is ingested, THE System SHALL extract text content for embedding generation
2. THE System SHALL generate fixed-length numerical vector embeddings from text content
3. THE System SHALL store embeddings using pgvector's VECTOR data type
4. WHEN an embedding is generated, THE System SHALL update embedding_status to ready
5. THE System SHALL support embeddings with configurable dimensionality

### Requirement 3: Provide Synchronous Ingestion API

**User Story:** As a developer, I want to ingest JSON objects through a dedicated API, so that I can add data to the system programmatically.

#### Acceptance Criteria

1. THE Ingestion_Service SHALL provide a method or API endpoint for accepting JSON objects
2. WHEN the ingestion endpoint receives a JSON object, THE System SHALL validate the input
3. WHEN a valid JSON object is received, THE System SHALL persist it to PostgreSQL synchronously
4. WHEN an object is persisted, THE System SHALL compute and store its embedding synchronously
5. THE Ingestion_Service SHALL be implemented as a separate component that can be replaced without schema changes

### Requirement 4: Support Semantic Search via Vector Similarity

**User Story:** As a developer, I want to search for objects by semantic meaning, so that I can find relevant data based on conceptual similarity rather than exact matches.

#### Acceptance Criteria

1. WHEN a search query is received, THE Search_Service SHALL convert the query text to a vector embedding
2. THE Search_Service SHALL perform similarity search using pgvector with cosine or L2 distance
3. WHEN similarity search completes, THE System SHALL return matching object IDs ranked by similarity
4. THE Search_Service SHALL retrieve and return full JSON objects for matching IDs
5. THE System SHALL only search objects with embedding_status equal to ready

### Requirement 5: Support Combined Structured and Semantic Queries

**User Story:** As a developer, I want to combine semantic search with structured filters, so that I can narrow results using both meaning and specific field values.

#### Acceptance Criteria

1. THE Search_Service SHALL support filtering by JSONB field values
2. WHEN both semantic and structured filters are provided, THE System SHALL apply both constraints
3. THE System SHALL execute combined queries as single PostgreSQL operations
4. THE System SHALL return only objects matching all specified criteria
5. THE Search_Service SHALL support standard JSON path queries for field filtering

### Requirement 6: Ensure PostgreSQL as Single Source of Truth

**User Story:** As a system architect, I want PostgreSQL to be the only persistent data store, so that I can maintain strong consistency and simplify the architecture.

#### Acceptance Criteria

1. THE System SHALL store all JSON objects exclusively in PostgreSQL
2. THE System SHALL store all vector embeddings exclusively in PostgreSQL using pgvector
3. THE System SHALL store all metadata exclusively in PostgreSQL
4. THE System SHALL NOT use external caching layers, message queues, or cloud services
5. THE System SHALL execute all operations on a single local machine

### Requirement 7: Support Evolutionary Architecture for Ingestion

**User Story:** As a system architect, I want the ingestion design to support future async processing, so that I can scale the system without architectural changes.

#### Acceptance Criteria

1. THE Ingestion_Service SHALL be implemented as a separate, replaceable component
2. THE Object_Store schema SHALL support both synchronous and asynchronous ingestion patterns
3. WHEN ingestion is moved to background workers, THE System SHALL require no schema changes
4. WHEN ingestion is moved to queue-based processing, THE System SHALL require no schema changes
5. THE embedding_status field SHALL enable tracking of async embedding generation

### Requirement 8: Initialize PostgreSQL with Required Extensions

**User Story:** As a developer, I want the system to initialize PostgreSQL with required extensions, so that I can start using the system immediately.

#### Acceptance Criteria

1. THE System SHALL provide a Docker Compose configuration for PostgreSQL
2. WHEN PostgreSQL starts, THE System SHALL enable the pgvector extension
3. THE System SHALL use the latest stable version of PostgreSQL
4. THE System SHALL expose PostgreSQL on a configurable port for local access
5. THE Docker Compose configuration SHALL include volume mounting for data persistence

### Requirement 9: Implement Core System in Go with HTTP API

**User Story:** As a developer, I want the system implemented in Go with an HTTP API, so that I can integrate it with other services and applications.

#### Acceptance Criteria

1. THE System SHALL be implemented using the Go programming language
2. THE System SHALL use a PostgreSQL driver compatible with pgvector
3. THE System SHALL provide clear separation between ingestion and search components
4. THE System SHALL handle database connections with proper pooling and error handling
5. THE System SHALL provide an HTTP REST API for ingestion and search operations
6. THE System SHALL accept and return JSON payloads for all API endpoints
7. THE System SHALL use standard HTTP status codes for responses
8. THE System SHALL provide health check endpoint for monitoring

### Requirement 11: Provide HTTP API Endpoints

**User Story:** As a developer, I want to interact with the system via HTTP API, so that I can integrate it into my applications and services.

#### Acceptance Criteria

1. THE System SHALL provide a POST /api/v1/ingest endpoint for ingesting JSON objects
2. THE System SHALL provide a POST /api/v1/search endpoint for semantic search queries
3. THE System SHALL provide a GET /api/v1/objects/:id endpoint for retrieving objects by ID
4. THE System SHALL provide a POST /api/v1/retry/:id endpoint for retrying embedding generation
5. THE System SHALL provide a GET /health endpoint for health checks
6. WHEN an API request succeeds, THE System SHALL return appropriate 2xx status codes
7. WHEN an API request fails, THE System SHALL return appropriate 4xx or 5xx status codes with error details
8. THE System SHALL validate request payloads and return 400 Bad Request for invalid inputs

### Requirement 10: Handle Embedding Generation Errors

**User Story:** As a developer, I want the system to handle embedding generation failures gracefully, so that data is not lost when embedding services are unavailable.

#### Acceptance Criteria

1. WHEN embedding generation fails, THE System SHALL still persist the JSON object
2. WHEN embedding generation fails, THE System SHALL set embedding_status to pending
3. THE System SHALL allow retry of embedding generation for objects with pending status
4. WHEN an embedding is successfully generated after retry, THE System SHALL update embedding_status to ready
5. THE System SHALL log embedding generation errors with sufficient detail for debugging
