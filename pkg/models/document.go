package models

import "time"

// Document represents a document with its metadata
type Document struct {
	ID          string            `json:"id"`
	FilePath    string            `json:"file_path"`
	Title       string            `json:"title"`
	Content     string            `json:"content"`
	Metadata    map[string]string `json:"metadata"`
	ProcessedAt time.Time         `json:"processed_at"`
	ChunkCount  int               `json:"chunk_count"`
}

// Chunk represents a text chunk suitable for RAG
type Chunk struct {
	ID         string            `json:"id"`
	DocumentID string            `json:"document_id"`
	Content    string            `json:"content"`
	Index      int               `json:"index"`
	StartPos   int               `json:"start_pos"`
	EndPos     int               `json:"end_pos"`
	Metadata   map[string]string `json:"metadata"`
}

// ChunkConfig defines configuration for text chunking
type ChunkConfig struct {
	ChunkSize    int     // Size of each chunk in characters
	OverlapSize  int     // Overlap between chunks in characters
	MinChunkSize int     // Minimum chunk size
	MaxChunkSize int     // Maximum chunk size (optional)
	Separator    string  // Separator to use for splitting (e.g., "\n\n", ".", etc.)
}

// DefaultChunkConfig returns a sensible default configuration for RAG
func DefaultChunkConfig() ChunkConfig {
	return ChunkConfig{
		ChunkSize:    1000,  // 1000 characters per chunk
		OverlapSize:  200,   // 200 character overlap for context continuity
		MinChunkSize: 100,   // Don't create chunks smaller than 100 chars
		MaxChunkSize: 2000,  // Maximum chunk size
		Separator:    "\n\n", // Split on paragraph boundaries
	}
}
