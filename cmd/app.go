package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"usachev.ru/RagIndex/pkg/agent"
	"usachev.ru/gigachat-api"
)

func getIndexPath() string {
	// Try to get the executable's directory
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		// If running from bin/, go up one level
		if filepath.Base(exeDir) == "bin" {
			return filepath.Join(filepath.Dir(exeDir), "index", "vector_index.json")
		}
		return filepath.Join(exeDir, "index", "vector_index.json")
	}

	// Fallback to current working directory
	return "index/vector_index.json"
}

//Что такое фуксия?
func main() {
	fmt.Println("=== RAG Terminal App ===")
	fmt.Println("Загрузка компонентов...")

	// Get index path
	indexPath := getIndexPath()

	// Check if index file exists
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		// Try absolute path as fallback
		indexPath = "/Users/sergeyusachev/Projects/GoProjects/GigaChatRAG/RAG_index/index/vector_index.json"
	}

	fmt.Printf("Используется индекс: %s\n", indexPath)

	// Initialize GigaChat client
	gigaChatClient, err := gigachat.GetGigaChatClient()
	if err != nil {
		fmt.Printf("Ошибка инициализации GigaChat клиента: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ GigaChat клиент инициализирован")

	// Initialize RAG agent
	ragAgent, err := agent.DefaultRagAgent(indexPath, gigaChatClient)
	if err != nil {
		fmt.Printf("Ошибка инициализации RAG агента: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ RAG агент инициализирован")

	// Display index statistics
	stats := ragAgent.GetIndexStats()
	fmt.Printf("\nСтатистика индекса:\n")
	fmt.Printf("  Количество фрагментов: %v\n", stats["size"])
	fmt.Printf("  Размерность эмбеддингов: %v\n", stats["embedding_dimension"])
	fmt.Printf("  Средняя длина фрагмента: %v символов\n", stats["avg_content_length"])

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("Готово! Задайте вопрос (или 'exit' для выхода)")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	// Create scanner for user input
	scanner := bufio.NewScanner(os.Stdin)

	// Main interaction loop
	for {
		fmt.Print("Вопрос: ")

		// Read user input
		if !scanner.Scan() {
			break
		}

		question := strings.TrimSpace(scanner.Text())

		// Check for exit command
		if question == "exit" || question == "quit" || question == "выход" {
			fmt.Println("До свидания!")
			break
		}

		// Skip empty questions
		if question == "" {
			continue
		}

		// Process the question
		fmt.Println("\nПоиск релевантных фрагментов...")

		answer, searchResults, err := ragAgent.Ask(question)
		if err != nil {
			fmt.Printf("Ошибка: %v\n\n", err)
			continue
		}

		// Display search results
		fmt.Printf("\nНайдено фрагментов: %d\n", len(searchResults))
		for i, result := range searchResults {
			fmt.Printf("  %d. Релевантность: %.2f (ID: %s)\n", i+1, result.Similarity, result.ChunkID)
		}

		// Display the answer
		fmt.Println("\n" + strings.Repeat("-", 60))
		fmt.Println("Ответ:")
		fmt.Println(strings.Repeat("-", 60))
		fmt.Println(answer)
		fmt.Println(strings.Repeat("-", 60) + "\n")
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Ошибка чтения ввода: %v\n", err)
		os.Exit(1)
	}
}
