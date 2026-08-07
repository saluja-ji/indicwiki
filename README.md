# 🏛️ Indic Literature Assistant

[![Go Version](https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Google Gemini](https://img.shields.io/badge/LLM-Google%20Gemini-4285F4?style=flat&logo=google)](https://ai.google.dev/)
[![Wikimedia Commons](https://img.shields.io/badge/Archives-Wikimedia%20Commons-339966?style=flat&logo=wikimedia-commons)](https://commons.wikimedia.org/)
[![Wikisource](https://img.shields.io/badge/Texts-Wikisource-000000?style=flat&logo=wikisource)](https://wikisource.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

An intelligent, authentic conversational AI assistant and digital archive explorer dedicated to **Indic literature, philosophy, and cultural heritage**. Powered by **Google Gemini (via the Google Agent Development Kit - ADK)**, **Wikimedia Commons**, and **Wikisource**, this application delivers strictly-scoped, hallucination-resistant literary discussions and instant access to public-domain digitized manuscripts and books.

---

## 🌟 Key Highlights

- **🎯 Strict Author-Scoped Conversations**: The AI assistant strictly confines its context to the selected author's verified philosophy, themes, historical context, and cataloged works, rejecting off-topic hallucinations.
- **🏛️ Direct Wikimedia Commons & Wikisource Grounding**: Users requesting to read or download books are dynamically redirected to authentic scanned manuscripts (`.pdf`, `.djvu`) on Wikimedia Commons or Wikisource.
- **✨ Dynamic Author & Category Discovery**: Search for *any* Indian writer or explore Wikimedia Category collections (e.g., *Marathi Sahitya*, *Bengali Renaissance*, *Sanskrit Classics*, *Hindi Literature*) with live cataloging and local persistence.
- **⚡ High-Performance Concurrency & Caching**: Bounded parallel worker pools, rate-limiting, and dual-layer in-memory caching protect Wikimedia APIs from rate limits while providing sub-second responses.
- **💻 Zero-Dependency Modern Web UI**: Fast, responsive single-page web interface with a curated Heritage Portal, active author workspaces, thought-starters, and smooth dark/light aesthetic styling without external frontend frameworks.

---

## 🏗️ Architecture Overview

```mermaid
graph TD
    User([User / Browser]) <-->|HTTP / JSON| Router[Go Chi HTTP Router]
    
    subgraph Frontend [Vanilla Web Client]
        UI[Heritage Portal & Chat Workspace]
    end
    
    subgraph Backend [Go Backend Server]
        Router --> Static[Static File Server /web]
        Router --> AuthHandler[Authors & Catalog Handler]
        Router --> DiscHandler[Wikimedia Discovery Handler]
        Router --> ChatHandler[Chat & Intent Handler]
        
        ChatHandler --> IntentEngine[Deterministic Intent Detector]
        
        IntentEngine -->|Book Request| RedirectFlow[Return Commons Scanned Book URL]
        IntentEngine -->|Ambiguous Request| ClarifyFlow[Request Book Clarification]
        IntentEngine -->|Chat / Question| LLMClient[Google ADK Gemini Client]
        
        DiscHandler --> WMClient[Wikimedia Client Engine]
        WMClient -->|Category/Author Search| MediaWikiAPI[(Wikimedia Commons & Wikisource APIs)]
        
        AuthHandler <--> ConfigStore[(authors.json / sync.RWMutex)]
        DiscHandler --> ConfigStore
    end
    
    LLMClient <-->|Scoped System Prompt| GeminiAPI[(Google Gemini API)]
```

---

## 🚀 Quick Start

### 1. Prerequisites

- **Go**: Version `1.24` or higher installed ([Download Go](https://go.dev/dl/))
- **Google Gemini API Key**: Obtain a free API key from [Google AI Studio](https://aistudio.google.com/)
- **Git** (optional, for cloning)

### 2. Installation

Clone the repository or navigate to the project directory:

```bash
cd /home/pushpit-saluja/iithprj
```

Install Go dependencies:

```bash
go mod download
```

### 3. Environment Configuration

Create a `.env` file in the root directory (or set environment variables in your shell):

```bash
# Required for LLM chat capabilities
GOOGLE_API_KEY="your-google-ai-studio-api-key"

# Optional configurations (defaults shown)
PORT=8080
GEMINI_MODEL="gemini-2.0-flash"
AUTHORS_FILE="authors.json"
```

### 4. Run the Server

Start the Go server:

```bash
go run ./cmd/server
```

Open your browser and navigate to:
```
http://localhost:8080
```

---

## 🐳 Running with Docker

Build and run using the optimized multi-stage Docker container:

```bash
# Build Docker image
docker build -t indic-lit-assistant .

# Run container
docker run -d -p 8080:8080 -e GOOGLE_API_KEY="your-google-api-key" --name indic-assistant indic-lit-assistant
```

---

## 📡 API Reference

### 1. `GET /api/authors`
Returns the complete list of cataloged authors and their digitized books.

**Response:**
```json
{
  "authors": [
    {
      "name": "Rabindranath Tagore",
      "books": [
        {
          "title": "Gitanjali",
          "commons_url": "https://commons.wikimedia.org/wiki/Category:Gitanjali"
        }
      ]
    }
  ]
}
```

---

### 2. `POST /api/chat`
Processes conversational queries with intent routing (LLM chat vs. digital manuscript redirect).

**Request:**
```json
{
  "author": "Rabindranath Tagore",
  "message": "What are the spiritual themes in Gitanjali?",
  "history": []
}
```

**Response (Chat Answer):**
```json
{
  "type": "answer",
  "content": "Gitanjali explores themes of devotional surrender, universal humanism, the divine presence in everyday nature, and the intimate bond between the seeker and the divine..."
}
```

**Response (Book Access Redirect):**
```json
{
  "type": "redirect",
  "content": "https://commons.wikimedia.org/wiki/Category:Gitanjali",
  "book_title": "Gitanjali"
}
```

---

### 3. `POST /api/authors/discover`
Discovers and catalogs new authors or whole category collections dynamically from Wikimedia Commons and Wikisource.

**Request (Single Author):**
```json
{
  "name": "Sarojini Naidu"
}
```

**Request (Category Collection):**
```json
{
  "name": "Category:Marathi-language_books"
}
```

---

### 4. `GET /api/categories/explore?category=...`
Explores subcategories and digitized works under a specific Wikimedia Commons category.

---

## 🧪 Running Tests

Run all unit and integration tests:

```bash
# Run unit tests
go test -v ./internal/...

# Run with race detector
go test -race -v ./internal/...

# Run live network integration tests (skips short mode)
go test -v ./internal/wikimedia
```

---

## 📂 Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go             # Application entry point, HTTP routing, graceful shutdown
├── internal/
│   ├── config/
│   │   ├── config.go           # Authors dataset loader, thread-safe memory store & persistence
│   │   └── config_test.go      # Unit tests for config loading and persistence
│   ├── handlers/
│   │   ├── authors.go          # HTTP handlers for /api/authors & /api/authors/discover
│   │   └── chat.go             # HTTP handler for /api/chat orchestrating intent & LLM
│   ├── intent/
│   │   ├── detect.go           # Rule-based intent detection engine (redirect/clarify/chat)
│   │   └── detect_test.go      # Comprehensive intent test suite
│   ├── llm/
│   │   ├── client.go           # Google ADK / Gemini API client wrapper with retries
│   │   └── prompt.go           # Scoped prompt engineering templates
│   └── wikimedia/
│       ├── client.go           # MediaWiki API scraper, bounded worker pool & TTL cache
│       └── client_test.go      # Title cleaning & live discovery tests
├── web/
│   ├── index.html              # Single-page UI with Heritage Portal & Author Workspace
│   ├── style.css               # Clean typography, responsive layouts, glassmorphism tokens
│   └── app.js                  # Frontend state management, dynamic discovery & markdown parser
├── authors.json                # Preloaded dataset of 100+ authors and hundreds of digitized books
├── Dockerfile                  # Production multi-stage Alpine Docker container
├── go.mod                      # Go module definitions
├── go.sum                      # Go dependency checksums
└── PROJECT_DOCUMENTATION.md    # In-depth architectural and technical explanation document
```

---

## 📚 Detailed Documentation

For a comprehensive deep dive into the system architecture, mathematical models, intent routing algorithms, Wikimedia API crawling techniques, and thread-safety mechanisms, please read [PROJECT_DOCUMENTATION.md](file:///home/pushpit-saluja/iithprj/PROJECT_DOCUMENTATION.md).

---

## 📜 License

This project is licensed under the MIT License — see the LICENSE file for details. Digitized book scans and metadata are sourced from public-domain and Creative Commons resources on Wikimedia Commons and Wikisource.
