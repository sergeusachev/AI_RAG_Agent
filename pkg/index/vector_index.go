package index

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"

	"usachev.ru/RagIndex/pkg/models"
)

// VectorEntry represents a chunk with its embedding
type VectorEntry struct {
	ChunkID   string            `json:"chunk_id"`
	Embedding []float64         `json:"embedding"`
	Content   string            `json:"content"`
	Metadata  map[string]string `json:"metadata"`
}

// VectorIndex stores embeddings and provides search functionality
type VectorIndex struct {
	Entries []VectorEntry `json:"entries"`
}

// NewVectorIndex creates a new vector index
func NewVectorIndex() *VectorIndex {
	return &VectorIndex{
		Entries: make([]VectorEntry, 0),
	}
}

// AddEntry adds a new entry to the index
func (vi *VectorIndex) AddEntry(entry VectorEntry) {
	vi.Entries = append(vi.Entries, entry)
}

// AddChunkWithEmbedding adds a chunk and its embedding to the index
func (vi *VectorIndex) AddChunkWithEmbedding(chunk models.Chunk, embedding []float64) {
	entry := VectorEntry{
		ChunkID:   chunk.ID,
		Embedding: embedding,
		Content:   chunk.Content,
		Metadata:  chunk.Metadata,
	}
	vi.AddEntry(entry)
}

// SearchResult represents a search result with similarity score
type SearchResult struct {
	Entry      VectorEntry
	Similarity float64
}

// Search finds the most similar entries to the query embedding
func (vi *VectorIndex) Search(queryEmbedding []float64, topK int) []SearchResult {
	if len(vi.Entries) == 0 {
		return nil
	}

	results := make([]SearchResult, 0, len(vi.Entries))

	// Calculate cosine similarity for each entry
	for _, entry := range vi.Entries {
		similarity := cosineSimilarity(queryEmbedding, entry.Embedding)
		results = append(results, SearchResult{
			Entry:      entry,
			Similarity: similarity,
		})
	}

	// Sort by similarity (descending)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	// Return top K results
	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK]
}

// SaveToFile saves the index to a JSON file
func (vi *VectorIndex) SaveToFile(filepath string) error {
	data, err := json.MarshalIndent(vi, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal index: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// LoadFromFile loads the index from a JSON file
func LoadFromFile(filepath string) (*VectorIndex, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var index VectorIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("failed to unmarshal index: %w", err)
	}

	return &index, nil
}

// Size returns the number of entries in the index
func (vi *VectorIndex) Size() int {
	return len(vi.Entries)
}

// GetEmbeddingDimension returns the dimension of embeddings
func (vi *VectorIndex) GetEmbeddingDimension() int {
	if len(vi.Entries) == 0 {
		return 0
	}
	return len(vi.Entries[0].Embedding)
}

// cosineSimilarity calculates the cosine similarity between two vectors
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0.0
	}

	var dotProduct, normA, normB float64

	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	normA = math.Sqrt(normA)
	normB = math.Sqrt(normB)

	if normA == 0 || normB == 0 {
		return 0.0
	}

	return dotProduct / (normA * normB)
}

// GetStats returns statistics about the index
func (vi *VectorIndex) GetStats() map[string]interface{} {
	if len(vi.Entries) == 0 {
		return map[string]interface{}{
			"size":      0,
			"dimension": 0,
		}
	}

	totalContentLength := 0
	for _, entry := range vi.Entries {
		totalContentLength += len(entry.Content)
	}

	return map[string]interface{}{
		"size":                 vi.Size(),
		"embedding_dimension":  vi.GetEmbeddingDimension(),
		"avg_content_length":   totalContentLength / len(vi.Entries),
		"total_content_length": totalContentLength,
	}
}
