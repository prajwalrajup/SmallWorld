package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"smallworld/internal/errors"
	"smallworld/internal/models"
	"smallworld/internal/repository"
	"smallworld/internal/search"

	"github.com/google/uuid"
)

// IngestionService defines the interface for ingestion operations
type IngestionService interface {
	Ingest(ctx context.Context, data map[string]interface{}) (*models.Object, error)
	RetryEmbedding(ctx context.Context, objectID uuid.UUID) error
}

// SearchService defines the interface for search operations
type SearchService interface {
	Search(ctx context.Context, query search.SearchQuery) ([]repository.SearchResult, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Object, error)
}

// Handler provides HTTP endpoints for SmallWorld
type Handler struct {
	ingestionService IngestionService
	searchService    SearchService
	logger           *slog.Logger
}

// NewHandler creates a new HTTP handler
func NewHandler(ingestionService IngestionService, searchService SearchService, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		ingestionService: ingestionService,
		searchService:    searchService,
		logger:           logger,
	}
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

// SearchResultItem represents a single search result
type SearchResultItem struct {
	ID         string                 `json:"id"`
	Data       map[string]interface{} `json:"data"`
	Similarity float64                `json:"similarity"`
}

// ObjectResponse represents a single object response
type ObjectResponse struct {
	ID              string                 `json:"id"`
	Data            map[string]interface{} `json:"data"`
	EmbeddingStatus string                 `json:"embedding_status"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
}

// ErrorResponse represents API error responses
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// HandleIngest handles POST /api/v1/ingest
func (h *Handler) HandleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	// Parse request body
	var req IngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode ingest request", "error", err)
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}

	// Validate request
	if req.Data == nil {
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Data field is required")
		return
	}

	// Ingest object
	obj, err := h.ingestionService.Ingest(r.Context(), req.Data)
	if err != nil {
		h.logger.Error("ingestion failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "ingestion_failed", fmt.Sprintf("Failed to ingest object: %v", err))
		return
	}

	// Build response
	response := IngestResponse{
		ID:              obj.ID.String(),
		Data:            obj.Data,
		EmbeddingStatus: obj.EmbeddingStatus,
		CreatedAt:       obj.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.writeJSON(w, http.StatusCreated, response)
}

// HandleSearch handles POST /api/v1/search
func (h *Handler) HandleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	// Parse request body
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode search request", "error", err)
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}

	// Validate request
	if req.Query == "" {
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Query field is required")
		return
	}

	// Build search query
	query := search.SearchQuery{
		QueryText:     req.Query,
		Filters:       req.Filters,
		Limit:         req.Limit,
		MinSimilarity: req.MinSimilarity,
	}

	// Perform search
	results, err := h.searchService.Search(r.Context(), query)
	if err != nil {
		h.logger.Error("search failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "search_failed", fmt.Sprintf("Failed to perform search: %v", err))
		return
	}

	// Build response
	items := make([]SearchResultItem, len(results))
	for i, result := range results {
		items[i] = SearchResultItem{
			ID:         result.Object.ID.String(),
			Data:       result.Object.Data,
			Similarity: result.Similarity,
		}
	}

	response := SearchResponse{
		Results: items,
		Count:   len(items),
	}

	h.writeJSON(w, http.StatusOK, response)
}

// HandleGetObject handles GET /api/v1/objects/:id
func (h *Handler) HandleGetObject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	// Extract ID from URL path
	// Expected format: /api/v1/objects/{id}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/objects/")
	if path == "" || path == r.URL.Path {
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Object ID is required")
		return
	}

	// Parse UUID
	id, err := uuid.Parse(path)
	if err != nil {
		h.logger.Error("invalid UUID", "id", path, "error", err)
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Invalid UUID format")
		return
	}

	// Retrieve object
	obj, err := h.searchService.GetByID(r.Context(), id)
	if err != nil {
		if errors.IsNotFound(err) {
			h.writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("Object with ID %s not found", id))
			return
		}
		h.logger.Error("failed to retrieve object", "id", id, "error", err)
		h.writeError(w, http.StatusInternalServerError, "retrieval_failed", fmt.Sprintf("Failed to retrieve object: %v", err))
		return
	}

	// Build response
	response := ObjectResponse{
		ID:              obj.ID.String(),
		Data:            obj.Data,
		EmbeddingStatus: obj.EmbeddingStatus,
		CreatedAt:       obj.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:       obj.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.writeJSON(w, http.StatusOK, response)
}

// HandleRetry handles POST /api/v1/retry/:id
func (h *Handler) HandleRetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	// Extract ID from URL path
	// Expected format: /api/v1/retry/{id}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/retry/")
	if path == "" || path == r.URL.Path {
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Object ID is required")
		return
	}

	// Parse UUID
	id, err := uuid.Parse(path)
	if err != nil {
		h.logger.Error("invalid UUID", "id", path, "error", err)
		h.writeError(w, http.StatusBadRequest, "invalid_request", "Invalid UUID format")
		return
	}

	// Retry embedding generation
	err = h.ingestionService.RetryEmbedding(r.Context(), id)
	if err != nil {
		// Check if object is not found
		if errors.IsNotFound(err) {
			h.writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("Object with ID %s not found", id))
			return
		}
		// Check if object is not in pending status (validation error)
		if errors.IsValidationError(err) {
			h.writeError(w, http.StatusConflict, "invalid_status", err.Error())
			return
		}
		h.logger.Error("retry embedding failed", "id", id, "error", err)
		h.writeError(w, http.StatusInternalServerError, "retry_failed", fmt.Sprintf("Failed to retry embedding: %v", err))
		return
	}

	// Retrieve updated object
	obj, err := h.searchService.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to retrieve object after retry", "id", id, "error", err)
		h.writeError(w, http.StatusInternalServerError, "retrieval_failed", fmt.Sprintf("Retry succeeded but failed to retrieve object: %v", err))
		return
	}

	// Build response
	response := ObjectResponse{
		ID:              obj.ID.String(),
		Data:            obj.Data,
		EmbeddingStatus: obj.EmbeddingStatus,
		CreatedAt:       obj.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:       obj.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.writeJSON(w, http.StatusOK, response)
}

// HandleHealth handles GET /health
func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	response := HealthResponse{
		Status:  "healthy",
		Message: "SmallWorld is running",
	}

	h.writeJSON(w, http.StatusOK, response)
}

// writeJSON writes a JSON response with the given status code
func (h *Handler) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", "error", err)
	}
}

// writeError writes an error response with the given status code
func (h *Handler) writeError(w http.ResponseWriter, statusCode int, errorType string, message string) {
	response := ErrorResponse{
		Error:   errorType,
		Message: message,
	}
	h.writeJSON(w, statusCode, response)
}

