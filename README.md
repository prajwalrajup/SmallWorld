# SmallWorld

A local-only semantic retrieval system that stores structured JSON objects and supports meaning-based search using vector embeddings.

## Overview

SmallWorld is designed to be simple to implement initially and easy to evolve later. It uses PostgreSQL with pgvector for vector similarity search, storing JSON objects and their embeddings in a single database.

## Core Design Principles

- Everything runs on a single local machine
- PostgreSQL is the source of truth
- Data is stored as JSON objects
- Vector search augments structured queries
- Ingestion can evolve from sync to async without schema changes

## Dependencies

- PostgreSQL 16+ with pgvector extension
- Go 1.21+

## Quick Start

### 1. Start PostgreSQL with pgvector

```bash
docker-compose up -d
```

This will:
- Start PostgreSQL 16 with pgvector extension
- Create the `smallworld` database
- Run initialization scripts to create schema and indexes
- Expose PostgreSQL on port 5432

### 2. Verify Database Setup

```bash
docker-compose ps
docker-compose logs postgres
```

### 3. Configure Environment

```bash
cp .env.example .env
# Edit .env with your configuration if needed
```

### 4. Start the HTTP API Server (after implementation)

```bash
go mod download
go build -o smallworld ./cmd/smallworld
./smallworld
```

The API will be available at `http://localhost:8080`

### 5. Test the API

**Ingest a JSON object:**
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -d '{"data": {"title": "Hello World", "content": "This is a test document"}}'
```

**Search for objects:**
```bash
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{"query": "test document", "limit": 10}'
```

**Get object by ID:**
```bash
curl http://localhost:8080/api/v1/objects/{id}
```

**Health check:**
```bash
curl http://localhost:8080/health
```

```bash
cd backend
go mod download
go build -o smallworld ./cmd/smallworld
./smallworld --help
```

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      SmallWorld                         │
│                                                         │
│  ┌──────────────────┐         ┌──────────────────┐    │
│  │  Ingestion       │         │  Search          │    │
│  │  Service         │         │  Service         │    │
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

## Database Schema

```sql
CREATE TABLE objects (
    id UUID PRIMARY KEY,
    data JSONB NOT NULL,
    embedding VECTOR(1536),
    embedding_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_status CHECK (embedding_status IN ('pending', 'ready'))
);
```

## Development

### API Endpoints

**POST /api/v1/ingest** - Ingest a JSON object
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "title": "Introduction to Vector Databases",
      "content": "Vector databases enable semantic search...",
      "tags": ["database", "vectors", "search"]
    }
  }'
```

Response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "data": {
    "title": "Introduction to Vector Databases",
    "content": "Vector databases enable semantic search...",
    "tags": ["database", "vectors", "search"]
  },
  "embedding_status": "ready",
  "created_at": "2024-02-07T10:30:00Z"
}
```

**POST /api/v1/search** - Search for objects
```bash
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{
    "query": "semantic search capabilities",
    "limit": 5,
    "min_similarity": 0.7,
    "filters": {
      "tags": ["database"]
    }
  }'
```

Response:
```json
{
  "results": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "data": {
        "title": "Introduction to Vector Databases",
        "content": "Vector databases enable semantic search..."
      },
      "similarity": 0.92
    }
  ],
  "count": 1
}
```

**GET /api/v1/objects/:id** - Get object by ID
```bash
curl http://localhost:8080/api/v1/objects/550e8400-e29b-41d4-a716-446655440000
```

**POST /api/v1/retry/:id** - Retry embedding generation
```bash
curl -X POST http://localhost:8080/api/v1/retry/550e8400-e29b-41d4-a716-446655440000
```

**GET /health** - Health check
```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy",
  "database": "connected"
}
```

### Project Structure

```
smallworld/
├── backend/                 # Go application
│   ├── cmd/
│   │   └── smallworld/      # HTTP API server
│   ├── internal/
│   │   ├── api/             # HTTP handlers
│   │   ├── config/          # Configuration management
│   │   ├── embedding/       # Embedding generation
│   │   ├── ingestion/       # Ingestion service
│   │   ├── models/          # Data models
│   │   ├── repository/      # Database operations
│   │   └── search/          # Search service
│   ├── test/
│   │   └── integration/     # Integration tests
│   └── go.mod               # Go module definition
├── migrations/
│   └── init.sql             # Database initialization
├── docker-compose.yml       # PostgreSQL setup
├── .env.example             # Configuration template
└── README.md
```

### Running Tests

```bash
cd backend

# Unit tests
go test ./...

# Property-based tests (100 iterations minimum)
go test -v ./... -run Property

# Integration tests
go test -v ./test/integration/...
```

## Spec Documentation

Full specification documents are available in `.kiro/specs/semantic-retrieval-system/`:
- `requirements.md` - Detailed requirements with acceptance criteria
- `design.md` - Architecture and design decisions
- `tasks.md` - Implementation task list

## Next Steps

To start implementing SmallWorld, open `.kiro/specs/semantic-retrieval-system/tasks.md` and begin with Task 1.

## License

[Your License Here]
