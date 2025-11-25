package pdf

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ledongthuc/pdf"

	"usachev.ru/RagIndex/pkg/models"
)

// Extractor handles PDF text extraction
type Extractor struct {
	config ExtractorConfig
}

// ExtractorConfig defines configuration for PDF extraction
type ExtractorConfig struct {
	PreserveFormatting bool
	CleanWhitespace    bool
	ExtractMetadata    bool
}

// NewExtractor creates a new PDF extractor
func NewExtractor(config ExtractorConfig) *Extractor {
	return &Extractor{
		config: config,
	}
}

// DefaultExtractor creates an extractor with default settings
func DefaultExtractor() *Extractor {
	return NewExtractor(ExtractorConfig{
		PreserveFormatting: false,
		CleanWhitespace:    true,
		ExtractMetadata:    true,
	})
}

// ExtractFromFile extracts text from a PDF file
func (e *Extractor) ExtractFromFile(filePath string) (*models.Document, error) {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filePath)
	}

	// Open the PDF file
	file, reader, err := pdf.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	// Extract text from all pages
	var textBuilder strings.Builder
	numPages := reader.NumPage()

	for pageNum := 1; pageNum <= numPages; pageNum++ {
		page := reader.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		// Try to extract text, but skip pages with errors
		text, err := page.GetPlainText(nil)
		if err != nil {
			// Log error but continue with other pages
			fmt.Fprintf(os.Stderr, "Warning: failed to extract text from page %d: %v\n", pageNum, err)
			continue
		}

		textBuilder.WriteString(text)
		textBuilder.WriteString("\n\n") // Add page separator
	}

	content := textBuilder.String()

	// Check if we extracted any content
	if len(strings.TrimSpace(content)) == 0 {
		return nil, fmt.Errorf("no text content could be extracted from PDF")
	}

	// Clean whitespace if configured
	if e.config.CleanWhitespace {
		content = e.cleanText(content)
	}

	// Create document
	doc := &models.Document{
		ID:          uuid.New().String(),
		FilePath:    filePath,
		Title:       e.extractTitle(filePath),
		Content:     content,
		Metadata:    make(map[string]string),
		ProcessedAt: time.Now(),
	}

	// Extract metadata if configured
	if e.config.ExtractMetadata {
		doc.Metadata["num_pages"] = fmt.Sprintf("%d", numPages)
		doc.Metadata["file_name"] = filepath.Base(filePath)
		doc.Metadata["file_extension"] = filepath.Ext(filePath)

		// Try to extract PDF metadata
		trailer := reader.Trailer()
		if !trailer.IsNull() {
			info := trailer.Key("Info")
			if !info.IsNull() {
				title := info.Key("Title")
				if !title.IsNull() {
					doc.Metadata["pdf_title"] = title.String()
				}
				author := info.Key("Author")
				if !author.IsNull() {
					doc.Metadata["pdf_author"] = author.String()
				}
				subject := info.Key("Subject")
				if !subject.IsNull() {
					doc.Metadata["pdf_subject"] = subject.String()
				}
			}
		}
	}

	return doc, nil
}

// extractTitle extracts a title from the file path
func (e *Extractor) extractTitle(filePath string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	title := strings.TrimSuffix(base, ext)
	title = strings.ReplaceAll(title, "_", " ")
	title = strings.ReplaceAll(title, "-", " ")
	return title
}

// cleanText performs basic text cleaning
func (e *Extractor) cleanText(text string) string {
	// Remove excessive whitespace
	lines := strings.Split(text, "\n")
	var cleanedLines []string

	for _, line := range lines {
		// Trim whitespace from line
		line = strings.TrimSpace(line)
		if line != "" {
			cleanedLines = append(cleanedLines, line)
		}
	}

	// Join with single newline and collapse multiple newlines
	result := strings.Join(cleanedLines, "\n")
	result = strings.ReplaceAll(result, "\n\n\n", "\n\n")

	return result
}
