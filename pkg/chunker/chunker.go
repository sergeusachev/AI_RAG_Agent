package chunker

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"usachev.ru/RagIndex/pkg/models"
)

// Chunker handles text chunking for RAG
type Chunker struct {
	config models.ChunkConfig
}

// NewChunker creates a new text chunker with the given configuration
func NewChunker(config models.ChunkConfig) *Chunker {
	return &Chunker{
		config: config,
	}
}

// DefaultChunker creates a chunker with default settings
func DefaultChunker() *Chunker {
	return NewChunker(models.DefaultChunkConfig())
}

// ChunkDocument splits a document into chunks suitable for RAG
func (c *Chunker) ChunkDocument(doc *models.Document) ([]models.Chunk, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is nil")
	}

	if doc.Content == "" {
		return nil, fmt.Errorf("document content is empty")
	}

	chunks := c.splitIntoChunks(doc.Content)
	result := make([]models.Chunk, 0, len(chunks))

	for i, chunkText := range chunks {
		// Skip chunks that are too small
		if len(chunkText) < c.config.MinChunkSize {
			continue
		}

		chunk := models.Chunk{
			ID:         uuid.New().String(),
			DocumentID: doc.ID,
			Content:    chunkText,
			Index:      i,
			Metadata:   make(map[string]string),
		}

		// Copy document metadata to chunk
		for k, v := range doc.Metadata {
			chunk.Metadata[k] = v
		}

		// Add chunk-specific metadata
		chunk.Metadata["chunk_index"] = fmt.Sprintf("%d", i)
		chunk.Metadata["chunk_size"] = fmt.Sprintf("%d", len(chunkText))
		chunk.Metadata["document_title"] = doc.Title

		result = append(result, chunk)
	}

	// Update document chunk count
	doc.ChunkCount = len(result)

	return result, nil
}

// splitIntoChunks performs the actual text splitting with overlap
func (c *Chunker) splitIntoChunks(text string) []string {
	var chunks []string

	// First, try to split by separator (e.g., paragraph boundaries)
	if c.config.Separator != "" {
		chunks = c.splitBySeparator(text)
	} else {
		// If no separator, use character-based splitting
		chunks = c.splitBySize(text)
	}

	return chunks
}

// splitBySeparator splits text by a separator while respecting chunk size and overlap
func (c *Chunker) splitBySeparator(text string) []string {
	// Split text by separator
	segments := strings.Split(text, c.config.Separator)

	var chunks []string
	var currentChunk strings.Builder

	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}

		// Calculate potential chunk size
		potentialSize := currentChunk.Len() + len(segment) + len(c.config.Separator)

		if currentChunk.Len() > 0 && potentialSize > c.config.ChunkSize {
			// Current chunk is large enough, save it
			chunkText := currentChunk.String()
			chunks = append(chunks, strings.TrimSpace(chunkText))

			// Prepare overlap for next chunk
			overlapText := c.extractOverlap(chunkText)
			currentChunk.Reset()
			if overlapText != "" {
				currentChunk.WriteString(overlapText)
				currentChunk.WriteString(c.config.Separator)
			}
		}

		// Add segment to current chunk
		if currentChunk.Len() > 0 {
			currentChunk.WriteString(c.config.Separator)
		}
		currentChunk.WriteString(segment)

		// Handle max chunk size
		if c.config.MaxChunkSize > 0 && currentChunk.Len() > c.config.MaxChunkSize {
			// Split by character if chunk is too large
			largeChunk := currentChunk.String()
			subChunks := c.splitLargeChunk(largeChunk)
			chunks = append(chunks, subChunks[:len(subChunks)-1]...)

			// Keep last subchunk as start of next chunk
			currentChunk.Reset()
			currentChunk.WriteString(subChunks[len(subChunks)-1])
		}
	}

	// Add remaining chunk
	if currentChunk.Len() > 0 {
		chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
	}

	return chunks
}

// splitBySize splits text by character count with overlap
func (c *Chunker) splitBySize(text string) []string {
	var chunks []string
	textLen := len(text)
	start := 0

	for start < textLen {
		end := start + c.config.ChunkSize
		if end > textLen {
			end = textLen
		}

		// Try to break at word boundary
		if end < textLen {
			end = c.findWordBoundary(text, end)
		}

		chunk := text[start:end]
		chunks = append(chunks, strings.TrimSpace(chunk))

		// Move start position with overlap
		start = end - c.config.OverlapSize
		if start < 0 {
			start = 0
		}
	}

	return chunks
}

// splitLargeChunk splits a chunk that exceeds MaxChunkSize
func (c *Chunker) splitLargeChunk(text string) []string {
	var chunks []string
	textLen := len(text)
	start := 0

	chunkSize := c.config.ChunkSize
	if c.config.MaxChunkSize > 0 && c.config.MaxChunkSize < c.config.ChunkSize {
		chunkSize = c.config.MaxChunkSize
	}

	for start < textLen {
		end := start + chunkSize
		if end > textLen {
			end = textLen
		}

		// Try to break at word boundary
		if end < textLen {
			end = c.findWordBoundary(text, end)
		}

		chunk := text[start:end]
		chunks = append(chunks, strings.TrimSpace(chunk))

		start = end - c.config.OverlapSize
		if start < 0 {
			start = 0
		}
	}

	return chunks
}

// extractOverlap extracts the overlap portion from the end of a chunk
func (c *Chunker) extractOverlap(text string) string {
	if c.config.OverlapSize <= 0 || len(text) <= c.config.OverlapSize {
		return ""
	}

	overlapStart := len(text) - c.config.OverlapSize
	overlap := text[overlapStart:]

	// Try to start overlap at a word boundary
	for i, r := range overlap {
		if unicode.IsSpace(r) {
			return strings.TrimSpace(overlap[i:])
		}
	}

	return strings.TrimSpace(overlap)
}

// findWordBoundary finds the nearest word boundary before the given position
func (c *Chunker) findWordBoundary(text string, pos int) int {
	// Look backwards for a word boundary
	for i := pos; i > pos-100 && i > 0; i-- {
		if unicode.IsSpace(rune(text[i])) {
			return i
		}
	}
	// If no word boundary found, return original position
	return pos
}

// ChunkText is a convenience method to chunk raw text without a document
func (c *Chunker) ChunkText(text string, metadata map[string]string) ([]models.Chunk, error) {
	if text == "" {
		return nil, fmt.Errorf("text is empty")
	}

	doc := &models.Document{
		ID:       uuid.New().String(),
		Content:  text,
		Metadata: metadata,
	}

	if doc.Metadata == nil {
		doc.Metadata = make(map[string]string)
	}

	return c.ChunkDocument(doc)
}
