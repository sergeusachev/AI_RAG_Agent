package main

import (
	"fmt"
	"log"
	"os"

	"usachev.ru/RagIndex/pkg/embeddings"
	"usachev.ru/RagIndex/pkg/index"
)

func main() {
	// Get query from command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/search_index.go <query>")
		fmt.Println("Example: go run cmd/search_index.go \"экономические санкции\"")
		os.Exit(1)
	}

	query := os.Args[1]

	fmt.Printf("=== Semantic Search ===\n\n")
	fmt.Printf("Query: \"%s\"\n\n", query)

	// Load the vector index
	fmt.Println("Loading vector index...")
	vectorIndex, err := index.LoadFromFile("index/vector_index.json")
	if err != nil {
		log.Fatalf("Failed to load index: %v\nPlease run 'go run cmd/build_index.go' first.", err)
	}

	stats := vectorIndex.GetStats()
	fmt.Printf("✓ Loaded index with %d entries\n\n", stats["size"])

	// Create Ollama client
	fmt.Println("Generating query embedding...")
	ollamaClient := embeddings.DefaultOllamaClient()

	queryEmbedding, err := ollamaClient.GetEmbedding(query)
	if err != nil {
		log.Fatalf("Failed to generate embedding: %v", err)
	}
	fmt.Println("✓ Query embedding generated\n")

	// Search
	fmt.Println("Searching for relevant chunks...\n")
	results := vectorIndex.Search(queryEmbedding, 5)

	if len(results) == 0 {
		fmt.Println("No results found.")
		return
	}

	fmt.Printf("Found %d most relevant results:\n\n", len(results))
	fmt.Println("=" + string(make([]byte, 80)) + "\n")

	for i, result := range results {
		fmt.Printf("RESULT #%d (Similarity: %.4f)\n", i+1, result.Similarity)
		fmt.Println("-" + string(make([]byte, 80)))
		fmt.Printf("Chunk ID: %s\n", result.Entry.ChunkID)

		// Print metadata
		if len(result.Entry.Metadata) > 0 {
			fmt.Println("Metadata:")
			for k, v := range result.Entry.Metadata {
				fmt.Printf("  %s: %s\n", k, v)
			}
		}

		fmt.Println("\nContent:")
		// Show first 500 characters
		content := result.Entry.Content
		if len(content) > 500 {
			fmt.Printf("%s...\n", content[:500])
			fmt.Printf("\n[Content truncated, full length: %d characters]\n", len(content))
		} else {
			fmt.Println(content)
		}

		fmt.Println("\n" + "=" + string(make([]byte, 80)) + "\n")
	}

	fmt.Println("Search complete!")
}
