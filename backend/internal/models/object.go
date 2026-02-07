package models

import (
	"time"

	"github.com/google/uuid"
)

// Object represents a stored JSON object with metadata
type Object struct {
	ID              uuid.UUID              `json:"id"`
	Data            map[string]interface{} `json:"data"`
	Embedding       []float32              `json:"embedding,omitempty"`
	EmbeddingStatus string                 `json:"embedding_status"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

// EmbeddingStatus constants
const (
	EmbeddingStatusPending = "pending"
	EmbeddingStatusReady   = "ready"
)

// NewObject creates a new Object with generated UUID and timestamps
func NewObject(data map[string]interface{}) *Object {
	now := time.Now()
	return &Object{
		ID:              GenerateUUID(),
		Data:            data,
		Embedding:       nil,
		EmbeddingStatus: EmbeddingStatusPending,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// GenerateUUID generates a new UUID v4
func GenerateUUID() uuid.UUID {
	return uuid.New()
}

// UpdateTimestamp updates the UpdatedAt field to the current time
func (o *Object) UpdateTimestamp() {
	o.UpdatedAt = time.Now()
}

// SetEmbedding sets the embedding and updates status to ready
func (o *Object) SetEmbedding(embedding []float32) {
	o.Embedding = embedding
	o.EmbeddingStatus = EmbeddingStatusReady
	o.UpdateTimestamp()
}

// IsReady returns true if the object has a ready embedding
func (o *Object) IsReady() bool {
	return o.EmbeddingStatus == EmbeddingStatusReady
}

// IsPending returns true if the object has a pending embedding
func (o *Object) IsPending() bool {
	return o.EmbeddingStatus == EmbeddingStatusPending
}
