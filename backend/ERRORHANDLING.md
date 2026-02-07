# Error Handling and Logging Implementation

This document describes the error handling and logging improvements implemented in SmallWorld.

## Overview

The system now includes:
1. Structured logging with `log/slog`
2. Retry logic with exponential backoff for database operations
3. Proper error wrapping and context
4. Custom error types for better error classification

## Components

### 1. Structured Logging (log/slog)

All components use structured logging via `log/slog`:

- **JSON format**: All logs are output in JSON format for easy parsing
- **Log levels**: Support for debug, info, warn, and error levels
- **Contextual information**: Each log entry includes relevant context (IDs, operation names, etc.)
- **Configurable**: Log level can be set via `LOG_LEVEL` environment variable

Example:
```go
logger.Info("object ingested successfully",
    "object_id", obj.ID,
    "status", obj.EmbeddingStatus)
```

### 2. Retry Logic with Exponential Backoff

The `internal/retry` package provides retry functionality for transient failures:

**Configuration:**
- `MaxAttempts`: Maximum number of retry attempts (default: 3)
- `InitialDelay`: Initial delay before first retry (default: 100ms)
- `MaxDelay`: Maximum delay between retries (default: 5s)
- `Multiplier`: Backoff multiplier (default: 2.0)

**Usage:**
```go
err := retry.Do(ctx, retryConfig, logger, "database_operation", func(ctx context.Context) error {
    return performDatabaseOperation()
})
```

**Applied to:**
- Database connection initialization
- All database operations (Insert, Update, GetByID, VectorSearch, GetPendingEmbeddings)

### 3. Custom Error Types

The `internal/errors` package defines custom error types for better error classification:

**Error Types:**
- `ErrNotFound`: Resource not found
- `ErrInvalidInput`: Invalid input data
- `ErrInvalidStatus`: Invalid status transition
- `ErrDatabaseConnection`: Database connection failure
- `ErrEmbeddingGeneration`: Embedding generation failure
- `ErrContextCancelled`: Context was cancelled

**Structured Errors:**
- `ValidationError`: Validation errors with field and message
- `DatabaseError`: Database errors with operation context
- `EmbeddingError`: Embedding errors with text preview

**Helper Functions:**
```go
if errors.IsNotFound(err) {
    // Handle not found error
}

if errors.IsValidationError(err) {
    // Handle validation error
}
```

### 4. Error Wrapping and Context

All errors are properly wrapped with context using `fmt.Errorf` with `%w`:

```go
if err != nil {
    return fmt.Errorf("failed to insert object: %w", err)
}
```

This preserves the error chain and allows for error inspection using `errors.Is()` and `errors.As()`.

## Error Handling by Component

### Repository (PostgreSQL)

**Retry Logic:**
- All database operations use exponential backoff retry
- Retries on transient connection errors
- Does NOT retry on constraint violations (duplicate keys)

**Error Types:**
- Returns `errors.ErrNotFound` for missing resources
- Returns `DatabaseError` for database operation failures
- Returns `ValidationError` for invalid inputs

**Logging:**
- Debug logs for successful operations
- Error logs for failures with full context

### Ingestion Service

**Error Handling:**
- Validates JSON input before processing
- Handles embedding generation failures gracefully
- Persists objects with "pending" status if embedding fails
- Checks context cancellation before operations

**Logging:**
- Info logs for successful ingestion
- Error logs for embedding failures (but continues with persistence)
- Warn logs for empty text content

### Search Service

**Error Handling:**
- Validates query parameters before execution
- Returns custom error types for different failure modes
- Checks context cancellation before operations

**Logging:**
- Info logs for successful searches
- Debug logs for not found cases
- Error logs for failures with query context

### API Handlers

**Error Handling:**
- Validates request payloads
- Maps internal errors to appropriate HTTP status codes
- Returns structured error responses

**HTTP Status Code Mapping:**
- `400 Bad Request`: Validation errors, invalid input
- `404 Not Found`: Resource not found
- `409 Conflict`: Invalid status transitions
- `500 Internal Server Error`: Database errors, embedding errors
- `503 Service Unavailable`: Connection failures after retries

**Error Response Format:**
```json
{
    "error": "error_type",
    "message": "Human-readable error message"
}
```

## Configuration

### Environment Variables

- `LOG_LEVEL`: Set log level (debug, info, warn, error) - default: info
- `DATABASE_URL`: PostgreSQL connection string
- `MAX_CONNECTIONS`: Database connection pool size - default: 10

### Retry Configuration

Default retry configuration can be customized per component:
```go
retryConfig := retry.Config{
    MaxAttempts:  3,
    InitialDelay: 100 * time.Millisecond,
    MaxDelay:     5 * time.Second,
    Multiplier:   2.0,
}
```

## Best Practices

1. **Always check context cancellation** before long-running operations
2. **Use structured logging** with relevant context fields
3. **Wrap errors** with additional context using `fmt.Errorf` with `%w`
4. **Use custom error types** for better error classification
5. **Log at appropriate levels**:
   - Debug: Detailed operation information
   - Info: Normal operation events
   - Warn: Recoverable issues
   - Error: Operation failures
6. **Don't retry non-transient errors** (e.g., constraint violations)
7. **Provide user-friendly error messages** in API responses

## Testing

All error handling paths are tested:
- Unit tests verify error propagation
- Integration tests verify retry behavior
- API tests verify HTTP status code mapping

Run tests:
```bash
go test ./... -v
```

## Future Improvements

Potential enhancements:
1. Circuit breaker pattern for external services
2. Distributed tracing integration (OpenTelemetry)
3. Metrics collection (Prometheus)
4. Error rate monitoring and alerting
5. Configurable retry policies per operation type
