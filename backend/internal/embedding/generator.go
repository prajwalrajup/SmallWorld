package embedding

import "context"

// Generator creates vector embeddings from text content
type Generator interface {
	// Generate creates a vector embedding from text content
	Generate(ctx context.Context, text string) ([]float32, error)
}
