package agent

import (
	"fmt"

	"usachev.ru/RagIndex/pkg/embeddings"
	"usachev.ru/RagIndex/pkg/index"
	"usachev.ru/gigachat-api"
)

// RagAgent orchestrates RAG search with GigaChat to answer questions
type RagAgent struct {
	vectorIndex        *index.VectorIndex
	ollamaClient       *embeddings.OllamaClient
	gigaChatAgent      *gigachat.Agent
	topK               int
	systemPrompt       string
	similarityThreshold float64
	thresholdEnabled   bool
}

// RagAgentConfig holds configuration for RagAgent
type RagAgentConfig struct {
	IndexPath       string
	OllamaURL       string
	OllamaModel     string
	GigaChatClient  *gigachat.GigaChatClient
	TopK            int
	SystemPrompt    string
}

// NewRagAgent creates a new RagAgent with the provided configuration
func NewRagAgent(config RagAgentConfig) (*RagAgent, error) {
	// Load vector index
	vectorIndex, err := index.LoadFromFile(config.IndexPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load vector index: %w", err)
	}

	// Create Ollama client
	ollamaClient := embeddings.NewOllamaClient(config.OllamaURL, config.OllamaModel)

	// Create GigaChat agent
	gigaChatAgent, err := gigachat.NewAgent(config.GigaChatClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create GigaChat agent: %w", err)
	}

	// Set default values
	topK := config.TopK
	if topK <= 0 {
		topK = 3
	}

	systemPrompt := config.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = `Ты полезный ассистент, который отвечает на вопросы на основе предоставленного контекста.

ВАЖНЫЕ ПРАВИЛА:
1. ОБЯЗАТЕЛЬНО используй цитаты из контекста в своем ответе
2. После каждого факта или утверждения указывай источник в формате [Источник N], где N - номер фрагмента из контекста
3. Если информации в контексте недостаточно, четко укажи это и не придумывай факты
4. Цитируй точно, не искажай информацию из источников
5. Отвечай кратко и по существу, используя только информацию из предоставленных источников`
	}

	// Set system context
	gigaChatAgent.SetContext(systemPrompt)

	return &RagAgent{
		vectorIndex:        vectorIndex,
		ollamaClient:       ollamaClient,
		gigaChatAgent:      gigaChatAgent,
		topK:               topK,
		systemPrompt:       systemPrompt,
		similarityThreshold: 0.77,
		thresholdEnabled:   true,
	}, nil
}

// DefaultRagAgent creates a RagAgent with default settings
func DefaultRagAgent(indexPath string, gigaChatClient *gigachat.GigaChatClient) (*RagAgent, error) {
	config := RagAgentConfig{
		IndexPath:      indexPath,
		OllamaURL:      "http://localhost:11434",
		OllamaModel:    "nomic-embed-text",
		GigaChatClient: gigaChatClient,
		TopK:           3,
		SystemPrompt:   "",
	}
	return NewRagAgent(config)
}

// SearchResult holds information about a retrieved chunk
type SearchResult struct {
	Content    string
	Similarity float64
	ChunkID    string
}

// Search performs RAG search for the given query
func (ra *RagAgent) Search(query string) ([]SearchResult, error) {
	// Generate embedding for the query
	queryEmbedding, err := ra.ollamaClient.GetEmbedding(query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Search the vector index
	results := ra.vectorIndex.Search(queryEmbedding, ra.topK)

	// Convert to our SearchResult format
	searchResults := make([]SearchResult, len(results))
	for i, result := range results {
		searchResults[i] = SearchResult{
			Content:    result.Entry.Content,
			Similarity: result.Similarity,
			ChunkID:    result.Entry.ChunkID,
		}
	}

	return searchResults, nil
}

// Ask performs RAG search and sends the query with context to GigaChat
func (ra *RagAgent) Ask(question string) (string, []SearchResult, error) {
	// Perform RAG search
	searchResults, err := ra.Search(question)
	if err != nil {
		return "", nil, fmt.Errorf("failed to search: %w", err)
	}

	// Apply similarity threshold filter if enabled
	filteredResults := searchResults
	if ra.thresholdEnabled {
		filteredResults = ra.filterByThreshold(searchResults)
	}

	// Build context from filtered results
	context := ra.buildContext(filteredResults)

	// Create the full prompt with context
	prompt := ra.buildPrompt(context, question)

	// Send to GigaChat
	answer, err := ra.gigaChatAgent.SendMessage(prompt)
	if err != nil {
		return "", searchResults, fmt.Errorf("failed to get answer from GigaChat: %w", err)
	}

	return answer, searchResults, nil
}

// buildContext creates a context string from search results
func (ra *RagAgent) buildContext(results []SearchResult) string {
	if len(results) == 0 {
		return ""
	}

	context := "=== КОНТЕКСТ ДЛЯ ОТВЕТА ===\n\n"
	context += "Используй следующие фрагменты для ответа. ОБЯЗАТЕЛЬНО указывай номер источника после каждого факта!\n\n"

	for i, result := range results {
		context += fmt.Sprintf("[ИСТОЧНИК %d]\n", i+1)
		context += fmt.Sprintf("ID: %s\n", result.ChunkID)
		context += fmt.Sprintf("Релевантность: %.2f\n", result.Similarity)
		context += fmt.Sprintf("Содержание:\n%s\n", result.Content)
		context += fmt.Sprintf("%s\n\n", "---")
	}

	return context
}

// buildPrompt creates the full prompt with context and question
func (ra *RagAgent) buildPrompt(context, question string) string {
	if context == "" {
		return question
	}

	return fmt.Sprintf("%s\nВопрос: %s", context, question)
}

// GetIndexStats returns statistics about the loaded index
func (ra *RagAgent) GetIndexStats() map[string]interface{} {
	return ra.vectorIndex.GetStats()
}

// filterByThreshold filters search results by similarity threshold
func (ra *RagAgent) filterByThreshold(results []SearchResult) []SearchResult {
	filtered := make([]SearchResult, 0, len(results))
	for _, result := range results {
		if result.Similarity >= ra.similarityThreshold {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

// SetThreshold sets the similarity threshold value
func (ra *RagAgent) SetThreshold(threshold float64) {
	if threshold >= 0 && threshold <= 1 {
		ra.similarityThreshold = threshold
	}
}

// GetThreshold returns the current similarity threshold
func (ra *RagAgent) GetThreshold() float64 {
	return ra.similarityThreshold
}

// EnableThreshold enables similarity threshold filtering
func (ra *RagAgent) EnableThreshold() {
	ra.thresholdEnabled = true
}

// DisableThreshold disables similarity threshold filtering
func (ra *RagAgent) DisableThreshold() {
	ra.thresholdEnabled = false
}

// IsThresholdEnabled returns whether threshold filtering is enabled
func (ra *RagAgent) IsThresholdEnabled() bool {
	return ra.thresholdEnabled
}
