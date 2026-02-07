package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"smallworld/internal/models"
	"smallworld/internal/repository"
	"smallworld/internal/search"

	"github.com/google/uuid"
)

// mockIngestionService is a mock implementation of ingestion.Service
type mockIngestionService struct {
	ingestFunc func(ctx context.Context, data map[string]interface{}) (*models.Object, error)
	retryFunc  func(ctx context.Context, objectID uuid.UUID) error
}

func (m *mockIngestionService) Ingest(ctx context.Context, data map[string]interface{}) (*models.Object, error) {
	if m.ingestFunc != nil {
		return m.ingestFunc(ctx, data)
	}
	return nil, nil
}

func (m *mockIngestionService) RetryEmbedding(ctx context.Context, objectID uuid.UUID) error {
	if m.retryFunc != nil {
		return m.retryFunc(ctx, objectID)
	}
	return nil
}

// mockSearchService is a mock implementation of search.Service
type mockSearchService struct {
	searchFunc  func(ctx context.Context, query search.SearchQuery) ([]repository.SearchResult, error)
	getByIDFunc func(ctx context.Context, id uuid.UUID) (*models.Object, error)
}

func (m *mockSearchService) Search(ctx context.Context, query search.SearchQuery) ([]repository.SearchResult, error) {
	if m.searchFunc != nil {
		return m.searchFunc(ctx, query)
	}
	return nil, nil
}

func (m *mockSearchService) GetByID(ctx context.Context, id uuid.UUID) (*models.Object, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

func TestHandleHealth(t *testing.T) {
	handler := NewHandler(nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handler.HandleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response HealthResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response.Status)
	}
}

func TestHandleIngest_Success(t *testing.T) {
	testID := uuid.New()
	testData := map[string]interface{}{"title": "test"}
	testTime := time.Now()

	mockIngest := &mockIngestionService{
		ingestFunc: func(ctx context.Context, data map[string]interface{}) (*models.Object, error) {
			return &models.Object{
				ID:              testID,
				Data:            data,
				EmbeddingStatus: models.EmbeddingStatusReady,
				CreatedAt:       testTime,
			}, nil
		},
	}

	handler := NewHandler(mockIngest, nil, nil)

	reqBody := IngestRequest{Data: testData}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleIngest(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var response IngestResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.ID != testID.String() {
		t.Errorf("Expected ID %s, got %s", testID.String(), response.ID)
	}
	if response.EmbeddingStatus != models.EmbeddingStatusReady {
		t.Errorf("Expected status 'ready', got '%s'", response.EmbeddingStatus)
	}
}

func TestHandleIngest_InvalidJSON(t *testing.T) {
	handler := NewHandler(nil, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.HandleIngest(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleIngest_MissingData(t *testing.T) {
	handler := NewHandler(nil, nil, nil)

	reqBody := IngestRequest{Data: nil}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleIngest(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleGetObject_Success(t *testing.T) {
	testID := uuid.New()
	testData := map[string]interface{}{"title": "test"}
	testTime := time.Now()

	mockSearch := &mockSearchService{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Object, error) {
			if id == testID {
				return &models.Object{
					ID:              testID,
					Data:            testData,
					EmbeddingStatus: models.EmbeddingStatusReady,
					CreatedAt:       testTime,
					UpdatedAt:       testTime,
				}, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	handler := NewHandler(nil, mockSearch, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/objects/"+testID.String(), nil)
	w := httptest.NewRecorder()

	handler.HandleGetObject(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response ObjectResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.ID != testID.String() {
		t.Errorf("Expected ID %s, got %s", testID.String(), response.ID)
	}
}

func TestHandleGetObject_NotFound(t *testing.T) {
	testID := uuid.New()

	mockSearch := &mockSearchService{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Object, error) {
			return nil, repository.ErrNotFound
		},
	}

	handler := NewHandler(nil, mockSearch, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/objects/"+testID.String(), nil)
	w := httptest.NewRecorder()

	handler.HandleGetObject(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandleGetObject_InvalidUUID(t *testing.T) {
	handler := NewHandler(nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/objects/invalid-uuid", nil)
	w := httptest.NewRecorder()

	handler.HandleGetObject(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleSearch_Success(t *testing.T) {
	testID := uuid.New()
	testData := map[string]interface{}{"title": "test"}

	mockSearch := &mockSearchService{
		searchFunc: func(ctx context.Context, query search.SearchQuery) ([]repository.SearchResult, error) {
			return []repository.SearchResult{
				{
					Object: &models.Object{
						ID:              testID,
						Data:            testData,
						EmbeddingStatus: models.EmbeddingStatusReady,
					},
					Similarity: 0.95,
				},
			}, nil
		},
	}

	handler := NewHandler(nil, mockSearch, nil)

	reqBody := SearchRequest{Query: "test query"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/search", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleSearch(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response SearchResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Count != 1 {
		t.Errorf("Expected count 1, got %d", response.Count)
	}
	if len(response.Results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(response.Results))
	}
	if response.Results[0].Similarity != 0.95 {
		t.Errorf("Expected similarity 0.95, got %f", response.Results[0].Similarity)
	}
}

func TestHandleSearch_EmptyQuery(t *testing.T) {
	handler := NewHandler(nil, nil, nil)

	reqBody := SearchRequest{Query: ""}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/search", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleSearch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

