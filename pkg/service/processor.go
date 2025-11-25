package service

import (
	"fmt"
	"os"
	"path/filepath"

	"usachev.ru/RagIndex/pkg/chunker"
	"usachev.ru/RagIndex/pkg/models"
	"usachev.ru/RagIndex/pkg/pdf"
)

// ProcessorService is the main service for processing PDF files for RAG
type ProcessorService struct {
	extractor *pdf.Extractor
	chunker   *chunker.Chunker
}

// NewProcessorService creates a new processor service
func NewProcessorService(extractor *pdf.Extractor, chunker *chunker.Chunker) *ProcessorService {
	return &ProcessorService{
		extractor: extractor,
		chunker:   chunker,
	}
}

// DefaultProcessorService creates a processor service with default settings
func DefaultProcessorService() *ProcessorService {
	return &ProcessorService{
		extractor: pdf.DefaultExtractor(),
		chunker:   chunker.DefaultChunker(),
	}
}

// ProcessResult contains the results of processing a PDF file
type ProcessResult struct {
	Document *models.Document
	Chunks   []models.Chunk
	Error    error
}

// ProcessFile processes a single PDF file
func (s *ProcessorService) ProcessFile(filePath string) (*ProcessResult, error) {
	// Validate file
	if err := s.validateFile(filePath); err != nil {
		return nil, err
	}

	// Extract text from PDF
	doc, err := s.extractor.ExtractFromFile(filePath)
	if err != nil {
		return &ProcessResult{Error: err}, err
	}

	// Chunk the document
	chunks, err := s.chunker.ChunkDocument(doc)
	if err != nil {
		return &ProcessResult{Document: doc, Error: err}, err
	}

	return &ProcessResult{
		Document: doc,
		Chunks:   chunks,
		Error:    nil,
	}, nil
}

// ProcessDirectory processes all PDF files in a directory
func (s *ProcessorService) ProcessDirectory(dirPath string) ([]ProcessResult, error) {
	// Check if directory exists
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("directory does not exist: %s", dirPath)
	}

	// Find all PDF files
	pdfFiles, err := s.findPDFFiles(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to find PDF files: %w", err)
	}

	if len(pdfFiles) == 0 {
		return nil, fmt.Errorf("no PDF files found in directory: %s", dirPath)
	}

	// Process each file
	results := make([]ProcessResult, 0, len(pdfFiles))
	for _, pdfFile := range pdfFiles {
		result, err := s.ProcessFile(pdfFile)
		if err != nil {
			// Add failed result
			results = append(results, ProcessResult{Error: err})
			continue
		}
		results = append(results, *result)
	}

	return results, nil
}

// validateFile checks if the file exists and is a PDF
func (s *ProcessorService) validateFile(filePath string) error {
	// Check if file exists
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", filePath)
	}
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}

	// Check if it's a file (not a directory)
	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", filePath)
	}

	// Check if it's a PDF file
	ext := filepath.Ext(filePath)
	if ext != ".pdf" && ext != ".PDF" {
		return fmt.Errorf("file is not a PDF: %s", filePath)
	}

	return nil
}

// findPDFFiles finds all PDF files in a directory (non-recursive)
func (s *ProcessorService) findPDFFiles(dirPath string) ([]string, error) {
	var pdfFiles []string

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())
		if ext == ".pdf" || ext == ".PDF" {
			fullPath := filepath.Join(dirPath, entry.Name())
			pdfFiles = append(pdfFiles, fullPath)
		}
	}

	return pdfFiles, nil
}

// GetChunkStats returns statistics about chunks
func GetChunkStats(chunks []models.Chunk) map[string]interface{} {
	if len(chunks) == 0 {
		return map[string]interface{}{
			"count": 0,
		}
	}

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

	return map[string]interface{}{
		"count":     len(chunks),
		"total_size": totalSize,
		"avg_size":   avgSize,
		"min_size":   minSize,
		"max_size":   maxSize,
	}
}
