package embedding

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math"
)

// MockGenerator is a mock implementation of Generator for testing
// It generates random vectors of the configured dimension
type MockGenerator struct {
	dimension int
}

// NewMockGenerator creates a new mock embedding generator
func NewMockGenerator(dimension int) *MockGenerator {
	return &MockGenerator{
		dimension: dimension,
	}
}

// Generate creates a random vector embedding of the configured dimension
func (m *MockGenerator) Generate(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	// Generate random vector
	embedding := make([]float32, m.dimension)
	buf := make([]byte, 4)

	for i := 0; i < m.dimension; i++ {
		// Read random bytes
		if _, err := rand.Read(buf); err != nil {
			return nil, fmt.Errorf("failed to generate random value: %w", err)
		}

		// Convert to float32 in range [-1, 1]
		val := float64(binary.LittleEndian.Uint32(buf)) / float64(math.MaxUint32)
		embedding[i] = float32(val*2 - 1)
	}

	// Normalize the vector for cosine similarity
	normalize(embedding)

	return embedding, nil
}

// normalize normalizes a vector to unit length
func normalize(vec []float32) {
	var sum float64
	for _, v := range vec {
		sum += float64(v) * float64(v)
	}

	magnitude := math.Sqrt(sum)
	if magnitude > 0 {
		for i := range vec {
			vec[i] = float32(float64(vec[i]) / magnitude)
		}
	}
}
