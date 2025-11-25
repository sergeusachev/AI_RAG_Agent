# RAG Terminal App

Terminal application that combines RAG (Retrieval-Augmented Generation) with GigaChat to answer questions based on indexed documents.

## Features

- **Interactive terminal interface** for asking questions
- **Semantic search** using vector embeddings (Ollama)
- **AI-powered answers** via GigaChat API
- **Context-aware responses** based on relevant document chunks

## Prerequisites

1. **Ollama** running locally on `http://localhost:11434` with `nomic-embed-text` model
2. **GigaChat API** OAuth token (stored in file - see GigaChatApi module)
3. **Pre-built vector index** in `index/vector_index.json`

## Installation

### Build the application:

```bash
cd RAG_index
go build -o bin/app cmd/app.go
```

### Run the application:

```bash
cd RAG_index
./bin/app
```

Or run directly:

```bash
cd RAG_index
go run cmd/app.go
```

## Usage

1. Start the application
2. Wait for initialization (loads index and connects to GigaChat)
3. Type your question in Russian or English
4. The app will:
   - Search for relevant document chunks
   - Send them as context to GigaChat
   - Display the answer
5. Type `exit`, `quit`, or `выход` to quit

### Example Session:

```
=== RAG Terminal App ===
Загрузка компонентов...
✓ GigaChat клиент инициализирован
✓ RAG агент инициализирован

Статистика индекса:
  Количество фрагментов: 39
  Размерность эмбеддингов: 768
  Средняя длина фрагмента: 1194 символов

============================================================
Готово! Задайте вопрос (или 'exit' для выхода)
============================================================

Вопрос: Что такое Fuchsia?

Поиск релевантных фрагментов...

Найдено фрагментов: 3
  1. Релевантность: 0.85 (ID: chunk-001)
  2. Релевантность: 0.78 (ID: chunk-005)
  3. Релевантность: 0.72 (ID: chunk-012)

------------------------------------------------------------
Ответ:
------------------------------------------------------------
Fuchsia - это операционная система от Google...
------------------------------------------------------------

Вопрос: exit
До свидания!
```

## Architecture

### Components:

1. **RagAgent** (`pkg/agent/rag_agent.go`)
   - Orchestrates RAG search and GigaChat interaction
   - Manages vector index and embedding generation
   - Builds context from search results

2. **Terminal App** (`cmd/app.go`)
   - Interactive CLI interface
   - Handles user input/output
   - Displays search results and answers

3. **Dependencies**:
   - `pkg/index` - Vector index with cosine similarity search
   - `pkg/embeddings` - Ollama client for embeddings
   - `usachev.ru/gigachat-api` - GigaChat API client

## Configuration

### Default Settings:

- **Index path**: `index/vector_index.json`
- **Top K results**: 3 chunks
- **Ollama URL**: `http://localhost:11434`
- **Ollama model**: `nomic-embed-text`
- **GigaChat model**: `GigaChat-2`

### Custom Configuration:

Modify `cmd/app.go` or create a custom agent using `RagAgentConfig`:

```go
config := agent.RagAgentConfig{
    IndexPath:      "path/to/index.json",
    OllamaURL:      "http://localhost:11434",
    OllamaModel:    "nomic-embed-text",
    GigaChatClient: gigaChatClient,
    TopK:           5,  // Return top 5 chunks
    SystemPrompt:   "Custom system prompt...",
}
ragAgent, err := agent.NewRagAgent(config)
```

## Project Structure

```
RAG_index/
├── cmd/
│   ├── app.go              # Terminal application (NEW)
│   ├── process_pdf.go      # PDF processing CLI
│   ├── build_index.go      # Index building CLI
│   └── search_index.go     # Search CLI
├── pkg/
│   ├── agent/
│   │   └── rag_agent.go    # RAG orchestration agent (NEW)
│   ├── models/
│   ├── chunker/
│   ├── pdf/
│   ├── embeddings/
│   ├── index/
│   └── service/
├── bin/
│   └── app                 # Compiled binary
└── index/                  # Vector index data
```

## Troubleshooting

### "Failed to load vector index"
- Ensure `index/vector_index.json` exists
- Run `go run cmd/build_index.go` to create the index

### "Failed to generate query embedding"
- Check if Ollama is running: `curl http://localhost:11434`
- Ensure `nomic-embed-text` model is available: `ollama list`
- Pull the model if needed: `ollama pull nomic-embed-text`

### "Failed to get answer from GigaChat"
- Verify OAuth token is valid
- Check GigaChat API credentials
- Ensure network connectivity to Sber services

## License

This is part of the GigaChatRAG project.
