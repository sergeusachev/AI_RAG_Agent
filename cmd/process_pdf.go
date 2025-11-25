package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"

	"usachev.ru/RagIndex/pkg/models"
)

//Some OLLAMA requests return 500 ERROR - but most of calls are OK
//Fixing these errors - out of scope now

func main() {
	// Read the extracted text file
	textContent, err := os.ReadFile("pdf/Вечнозеленая Фуксия.txt")
	if err != nil {
		log.Fatalf("Failed to read text file: %v", err)
	}

	text := string(textContent)

	fmt.Println("=== Processing: Evergreen Fuchsia - Google's New OS ===\n")
	fmt.Printf("Content Length: %d characters\n", len(text))

	// Simple chunking - split by double newline
	paragraphs := strings.Split(text, "\n\n")
	fmt.Printf("Found %d paragraphs\n\n", len(paragraphs))

	// Create chunks
	var chunks []models.Chunk
	chunkSize := 1500
	overlap := 300

	var currentChunk strings.Builder
	chunkIndex := 0

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		// If adding this paragraph would exceed chunk size, save current chunk
		if currentChunk.Len() > 0 && currentChunk.Len()+len(para) > chunkSize {
			chunk := models.Chunk{
				ID:         uuid.New().String(),
				DocumentID: "fuchsia-os-2019",
				Content:    strings.TrimSpace(currentChunk.String()),
				Index:      chunkIndex,
				Metadata: map[string]string{
					"chunk_index": fmt.Sprintf("%d", chunkIndex),
					"author":      "Evgeny Zobnin",
					"year":        "2019",
					"language":    "Russian",
					"source":      "Xakep.ru",
					"topic":       "Google Fuchsia OS",
				},
			}
			chunks = append(chunks, chunk)
			chunkIndex++

			// Keep overlap
			content := currentChunk.String()
			if len(content) > overlap {
				currentChunk.Reset()
				currentChunk.WriteString(content[len(content)-overlap:])
			} else {
				currentChunk.Reset()
			}
		}

		currentChunk.WriteString(para)
		currentChunk.WriteString("\n\n")
	}

	// Add last chunk
	if currentChunk.Len() > 100 {
		chunk := models.Chunk{
			ID:         uuid.New().String(),
			DocumentID: "fuchsia-os-2019",
			Content:    strings.TrimSpace(currentChunk.String()),
			Index:      chunkIndex,
			Metadata: map[string]string{
				"chunk_index": fmt.Sprintf("%d", chunkIndex),
				"author":      "Evgeny Zobnin",
				"year":        "2019",
				"language":    "Russian",
				"source":      "Xakep.ru",
				"topic":       "Google Fuchsia OS",
			},
		}
		chunks = append(chunks, chunk)
	}

	fmt.Printf("Created %d chunks\n\n", len(chunks))

	// Statistics
	totalSize := 0
	minSize := len(chunks[0].Content)
	maxSize := len(chunks[0].Content)

	for _, chunk := range chunks {
		size := len(chunk.Content)
		totalSize += size
		if size < minSize {
			minSize = size
		}
		if size > maxSize {
			maxSize = size
		}
	}

	avgSize := totalSize / len(chunks)

	fmt.Println("Chunk Statistics:")
	fmt.Printf("  Total chunks: %d\n", len(chunks))
	fmt.Printf("  Average size: %d characters\n", avgSize)
	fmt.Printf("  Min size: %d characters\n", minSize)
	fmt.Printf("  Max size: %d characters\n", maxSize)
	fmt.Printf("  Total content: %d characters\n\n", totalSize)

	// Show first 3 chunks
	fmt.Println("=== Sample Chunks ===\n")
	for i := 0; i < 3 && i < len(chunks); i++ {
		chunk := chunks[i]
		preview := chunk.Content
		if len(preview) > 300 {
			preview = preview[:300] + "..."
		}
		fmt.Printf("Chunk #%d (ID: %s):\n", i+1, chunk.ID)
		fmt.Printf("  Size: %d characters\n", len(chunk.Content))
		fmt.Printf("  Preview: %s\n\n", preview)
	}

	// Save results
	fmt.Println("=== Saving Results ===")
	os.MkdirAll("index", 0755)

	// Save chunks as JSON
	chunksJSON, _ := json.MarshalIndent(chunks, "", "  ")
	if err := os.WriteFile("index/chunks.json", chunksJSON, 0644); err == nil {
		fmt.Printf("  ✓ Saved: index/chunks.json (%d chunks)\n", len(chunks))
	}

	// Save summary
	summary := map[string]interface{}{
		"document": map[string]string{
			"title":    "Evergreen Fuchsia: Studying Google's Android Replacement",
			"original": "Вечнозеленая Фуксия. Изучаем операционку, которую Google готовит на смену Android",
			"author":   "Evgeny Zobnin",
			"source":   "Xakep.ru",
			"year":     "2019",
			"language": "Russian",
			"topic":    "Google Fuchsia OS",
		},
		"statistics": map[string]int{
			"total_chunks": len(chunks),
			"avg_size":     avgSize,
			"min_size":     minSize,
			"max_size":     maxSize,
		},
	}

	summaryJSON, _ := json.MarshalIndent(summary, "", "  ")
	if err := os.WriteFile("index/summary.json", summaryJSON, 0644); err == nil {
		fmt.Println("  ✓ Saved: index/summary.json")
	}

	// Save first 10 chunks as individual files
	for i := 0; i < 10 && i < len(chunks); i++ {
		chunkJSON, _ := json.MarshalIndent(chunks[i], "", "  ")
		filename := fmt.Sprintf("index/chunk_%03d.json", i)
		os.WriteFile(filename, chunkJSON, 0644)
	}
	fmt.Println("  ✓ Saved: index/chunk_000.json to chunk_009.json")

	// Save a readable text version of first 5 chunks
	txtOutput := "Document: Evergreen Fuchsia: Studying Google's Android Replacement\n"
	txtOutput += "Author: Evgeny Zobnin\n"
	txtOutput += "Source: Xakep.ru (2019)\n"
	txtOutput += fmt.Sprintf("Total Chunks: %d\n\n", len(chunks))
	txtOutput += "Showing first 5 chunks:\n\n"
	txtOutput += strings.Repeat("=", 80) + "\n\n"

	for i := 0; i < 5 && i < len(chunks); i++ {
		txtOutput += fmt.Sprintf("CHUNK #%d\n", i+1)
		txtOutput += fmt.Sprintf("ID: %s\n", chunks[i].ID)
		txtOutput += fmt.Sprintf("Size: %d characters\n", len(chunks[i].Content))
		txtOutput += strings.Repeat("-", 80) + "\n"
		txtOutput += chunks[i].Content + "\n"
		txtOutput += strings.Repeat("=", 80) + "\n\n"
	}

	os.WriteFile("index/chunks_sample.txt", []byte(txtOutput), 0644)
	fmt.Println("  ✓ Saved: index/chunks_sample.txt (first 5 chunks)")

	fmt.Println("\n=== Processing Complete ===")
	fmt.Println("\nThe document has been processed and is ready for RAG!")
}
