package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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

func handleThresholdCommand(cmd string, ragAgent *agent.RagAgent) {
	parts := strings.Fields(cmd)

	if len(parts) < 2 {
		fmt.Println("Использование: /threshold [on|off|set|show]")
		return
	}

	subcommand := parts[1]

	switch subcommand {
	case "on":
		ragAgent.EnableThreshold()
		fmt.Printf("✓ Порог релевантности ВКЛЮЧЕН (%.2f)\n\n", ragAgent.GetThreshold())

	case "off":
		ragAgent.DisableThreshold()
		fmt.Printf("✓ Порог релевантности ВЫКЛЮЧЕН\n\n")

	case "set":
		if len(parts) < 3 {
			fmt.Println("Использование: /threshold set <значение>")
			fmt.Println("Пример: /threshold set 0.8\n")
			return
		}

		value, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			fmt.Printf("Ошибка: некорректное значение '%s'. Используйте число от 0.0 до 1.0\n\n", parts[2])
			return
		}

		if value < 0 || value > 1 {
			fmt.Println("Ошибка: значение должно быть от 0.0 до 1.0\n")
			return
		}

		ragAgent.SetThreshold(value)
		fmt.Printf("✓ Порог релевантности установлен: %.2f\n\n", value)

	case "show":
		fmt.Println("\nТекущие настройки порога релевантности:")
		fmt.Printf("  Порог: %.2f\n", ragAgent.GetThreshold())
		fmt.Printf("  Статус: ")
		if ragAgent.IsThresholdEnabled() {
			fmt.Println("ВКЛЮЧЕН")
		} else {
			fmt.Println("ВЫКЛЮЧЕН")
		}
		fmt.Println()

	default:
		fmt.Printf("Неизвестная команда: %s\n", subcommand)
		fmt.Println("Доступные команды: on, off, set, show\n")
	}
}

//Что такое фуксия?

/*
Вопрос: Что такое Fuchsia?
Вопрос: Кто разработал Fuchsia?
Вопрос: Какие особенности у Fuchsia?
*/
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

	// Display threshold settings
	fmt.Printf("\nНастройки порога релевантности:\n")
	fmt.Printf("  Порог: %.2f\n", ragAgent.GetThreshold())
	fmt.Printf("  Статус: ")
	if ragAgent.IsThresholdEnabled() {
		fmt.Println("ВКЛЮЧЕН")
	} else {
		fmt.Println("ВЫКЛЮЧЕН")
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("Готово! Задайте вопрос (или 'exit' для выхода)")
	fmt.Println("Команды:")
	fmt.Println("  /threshold on  - включить порог релевантности")
	fmt.Println("  /threshold off - выключить порог релевантности")
	fmt.Println("  /threshold set <значение> - установить порог (0.0-1.0)")
	fmt.Println("  /threshold show - показать текущие настройки")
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

		// Handle threshold commands
		if strings.HasPrefix(question, "/threshold") {
			handleThresholdCommand(question, ragAgent)
			continue
		}

		// Process the question
		fmt.Println("\nПоиск релевантных фрагментов...")

		answer, searchResults, err := ragAgent.Ask(question)
		if err != nil {
			fmt.Printf("Ошибка: %v\n\n", err)
			continue
		}

		// Display the answer
		fmt.Println("\n" + strings.Repeat("=", 60))
		fmt.Println("ОТВЕТ:")
		fmt.Println(strings.Repeat("=", 60))
		fmt.Println(answer)
		fmt.Println(strings.Repeat("=", 60))

		// Display source references
		fmt.Printf("\n📚 ИСПОЛЬЗОВАННЫЕ ИСТОЧНИКИ (%d найдено):\n", len(searchResults))
		fmt.Println(strings.Repeat("-", 60))
		for i, result := range searchResults {
			fmt.Printf("\n[Источник %d]\n", i+1)
			fmt.Printf("  ID: %s\n", result.ChunkID)
			fmt.Printf("  Релевантность: %.2f\n", result.Similarity)

			// Show first 150 characters of content
			preview := result.Content
			if len(preview) > 150 {
				preview = preview[:150] + "..."
			}
			fmt.Printf("  Превью: %s\n", strings.ReplaceAll(preview, "\n", " "))
		}
		fmt.Println(strings.Repeat("-", 60) + "\n")
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Ошибка чтения ввода: %v\n", err)
		os.Exit(1)
	}
}
