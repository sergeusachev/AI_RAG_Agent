package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"usachev.ru/RagIndex/pkg/embeddings"
	"usachev.ru/RagIndex/pkg/index"
	"usachev.ru/RagIndex/pkg/models"
)

func main() {
	fmt.Println("=== Building Vector Index with Ollama ===\n")

	// Load chunks from JSON
	fmt.Println("1. Loading chunks from index/chunks.json...")
	chunksData, err := os.ReadFile("index/chunks.json")
	if err != nil {
		log.Fatalf("Failed to read chunks.json: %v", err)
	}

	var chunks []models.Chunk
	if err := json.Unmarshal(chunksData, &chunks); err != nil {
		log.Fatalf("Failed to unmarshal chunks: %v", err)
	}

	fmt.Printf("   ✓ Loaded %d chunks\n\n", len(chunks))

	// Create Ollama client
	fmt.Println("2. Connecting to Ollama (nomic-embed-text)...")
	ollamaClient := embeddings.DefaultOllamaClient()
	fmt.Printf("   ✓ Connected to %s\n", ollamaClient.BaseURL)
	fmt.Printf("   ✓ Using model: %s\n\n", ollamaClient.Model)

	// Create vector index
	fmt.Println("3. Generating embeddings for each chunk...")
	vectorIndex := index.NewVectorIndex()

	startTime := time.Now()
	for i, chunk := range chunks {
		// Show progress
		if i%10 == 0 {
			fmt.Printf("   Processing chunk %d/%d...\n", i+1, len(chunks))
		}

		// Generate embedding
		embedding, err := ollamaClient.GetEmbedding(chunk.Content)
		if err != nil {
			log.Printf("   ⚠ Warning: Failed to generate embedding for chunk %d: %v", i, err)
			continue
		}

		// Add to index
		vectorIndex.AddChunkWithEmbedding(chunk, embedding)

		// Small delay to avoid overloading Ollama
		time.Sleep(50 * time.Millisecond)
	}

	duration := time.Since(startTime)
	fmt.Printf("   ✓ Generated %d embeddings in %.2f seconds\n", vectorIndex.Size(), duration.Seconds())
	fmt.Printf("   ✓ Average: %.2f seconds per embedding\n\n", duration.Seconds()/float64(vectorIndex.Size()))

	// Get stats
	stats := vectorIndex.GetStats()
	fmt.Println("4. Index Statistics:")
	fmt.Printf("   Total entries: %d\n", stats["size"])
	fmt.Printf("   Embedding dimension: %d\n", stats["embedding_dimension"])
	fmt.Printf("   Avg content length: %d characters\n", stats["avg_content_length"])
	fmt.Printf("   Total content: %d characters\n\n", stats["total_content_length"])

	// Save index to file
	fmt.Println("5. Saving vector index...")
	if err := vectorIndex.SaveToFile("index/vector_index.json"); err != nil {
		log.Fatalf("Failed to save index: %v", err)
	}
	fmt.Println("   ✓ Saved: index/vector_index.json")

	// Check file size
	fileInfo, _ := os.Stat("index/vector_index.json")
	fileSizeMB := float64(fileInfo.Size()) / (1024 * 1024)
	fmt.Printf("   ✓ File size: %.2f MB\n\n", fileSizeMB)

	fmt.Println("=== Index Building Complete ===")
	fmt.Println("Use: go run cmd/search_index.go \"your query\" to search")
}
