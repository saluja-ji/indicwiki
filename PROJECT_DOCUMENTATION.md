# 📚 Indic Literature Assistant — Comprehensive Technical & Architectural Documentation

---

## 📑 Table of Contents

1. [Executive Summary & Project Mission](#1-executive-summary--project-mission)
2. [High-Level Architecture & Component Map](#2-high-level-architecture--component-map)
3. [Deep-Dive Module Breakdown](#3-deep-dive-module-breakdown)
   - [3.1 Entry Point & Server Lifecycle (`cmd/server/main.go`)](#31-entry-point--server-lifecycle-cmdservermaingo)
   - [3.2 Thread-Safe Storage & Configuration Engine (`internal/config/config.go`)](#32-thread-safe-storage--configuration-engine-internalconfigconfiggo)
   - [3.3 Deterministic Intent Detection Engine (`internal/intent/detect.go`)](#33-deterministic-intent-detection-engine-internalintentdetectgo)
   - [3.4 Google ADK & LLM Client Integration (`internal/llm/client.go` & `prompt.go`)](#34-google-adk--llm-client-integration-internalllmclientgo--promptgo)
   - [3.5 High-Performance Wikimedia Engine (`internal/wikimedia/client.go`)](#35-high-performance-wikimedia-engine-internalwikimediaclientgo)
   - [3.6 HTTP Handlers & API Orchestration (`internal/handlers/`)](#36-http-handlers--api-orchestration-internalhandlers)
4. [Dataset Architecture & Pre-Cataloged Traditions (`authors.json`)](#4-dataset-architecture--pre-cataloged-traditions-authorsjson)
5. [Frontend Architecture & UI/UX State Machine (`web/`)](#5-frontend-architecture--uiux-state-machine-web)
6. [End-to-End Execution & Sequence Flows](#6-end-to-end-execution--sequence-flows)
   - [6.1 Conversational Chat Flow](#61-conversational-chat-flow)
   - [6.2 Book Request & Direct Redirection Flow](#62-book-request--direct-redirection-flow)
   - [6.3 Dynamic Author & Category Discovery Flow](#63-dynamic-author--category-discovery-flow)
7. [Concurrency, Performance & Rate Limiting Strategy](#7-concurrency-performance--rate-limiting-strategy)
8. [Testing, Quality Assurance & Edge Case Handling](#8-testing-quality-assurance--edge-case-handling)
9. [Deployment & Containerization (`Dockerfile`)](#9-deployment--containerization-dockerfile)
10. [Conclusion & Future Roadmap](#10-conclusion--future-roadmap)

---

## 1. Executive Summary & Project Mission

### 1.1 The Challenge
India possesses one of the world's most extensive, ancient, and linguistically diverse literary heritages, spanning Sanskrit, Bengali, Marathi, Hindi, Urdu, Tamil, Telugu, and many other traditions. Thousands of seminal works have been preserved in public-domain digital libraries, particularly **Wikimedia Commons** and **Wikisource**.

However, readers, researchers, and students face two major obstacles:
1. **Discoverability & Navigation**: Finding authenticated, digitized manuscripts (`.pdf`, `.djvu`, or transcribed texts) scattered across nested categories and media repositories is complex and non-intuitive.
2. **LLM Hallucinations & Lack of Grounding**: Generic large language models often blend authors together, invent non-existent quotes, or hallucinate plot details when asked about regional literary traditions. When users ask an LLM to "read the book", generic AI models may fabricate text or produce inaccurate summaries.

### 1.2 The Solution
The **Indic Literature Assistant** is a specialized, production-ready full-stack software application built in **Go (Golang)** with a clean, zero-dependency modern web frontend. It bridges modern AI with authenticated digital heritage archives through a hybrid architecture:

- **Deterministic Rule Routing**: User queries intending to access, download, or read physical book texts are deterministically intercepted *before* reaching the LLM and linked directly to authenticated scans on Wikimedia Commons.
- **Strict Author Scoping**: Conversational inquiries about literary style, historical context, philosophical themes, or character analysis are processed by **Google Gemini** (via Google ADK) using rigorously scoped system instructions that refuse out-of-scope queries.
- **Live Open-Archive Discovery**: Users can search for any Indian writer or browse entire linguistic collections in real time; the backend queries MediaWiki APIs, cleans and classifies metadata, and catalogs the new works locally.

---

## 2. High-Level Architecture & Component Map

The application follows a clean layered architecture with complete separation between routing, business logic, intent analysis, LLM communication, external archive scraping, and data persistence.

```mermaid
flowchart TB
    subgraph Client [Browser / Web Client]
        Portal["🏛️ Wikimedia Heritage Portal\n(Traditions & Curated Collections)"]
        Workspace["📖 Active Author Workspace\n(Author Card, Bookshelf, Thought-Starters)"]
        ChatUI["💬 Conversational Chat UI\n(Markdown, Streaming, Redirect Badges)"]
        Modal["✨ Live Discovery Modal\n(Search Author / Explore Category)"]
    end

    subgraph Server [Go Backend Application]
        Router["Chi HTTP Router / Middleware\n(CORS, Logging, Panic Recovery)"]
        
        subgraph Handlers [HTTP Handler Layer]
            H_Authors["AuthorsHandler\nGET /api/authors"]
            H_Discover["DiscoverAuthorHandler\nPOST /api/authors/discover"]
            H_Explore["CategoryExploreHandler\nGET /api/categories/explore"]
            H_Chat["ChatHandler\nPOST /api/chat"]
        end

        subgraph CoreServices [Core Business & Routing Logic]
            ConfigEngine["Config & Storage Engine\n(sync.RWMutex / In-Memory / File Persist)"]
            IntentDetector["Deterministic Intent Engine\n(Keyword Heuristics & Title Correlation)"]
            LLMModule["Google ADK / GenAI Client\n(Scoped System Prompt + Retry Engine)"]
            WMModule["Wikimedia Discovery Engine\n(Rate Limiter, 4-Worker Pool, Dual TTL Cache)"]
        end
    end

    subgraph External [External Services & Datastores]
        JSONFile[("authors.json\n(Local Disk Storage)")]
        GeminiAPI[("Google Gemini API\n(gemini-2.0-flash / ADK Runner)")]
        MediaWiki[("Wikimedia Commons & Wikisource\n(MediaWiki Action APIs)")]
    end

    Client <-->|REST / JSON| Router
    Router --> H_Authors
    Router --> H_Discover
    Router --> H_Explore
    Router --> H_Chat

    H_Authors <--> ConfigEngine
    H_Discover <--> ConfigEngine
    H_Discover <--> WMModule
    H_Explore <--> WMModule
    H_Chat --> IntentDetector
    H_Chat <--> ConfigEngine
    H_Chat <--> LLMModule

    ConfigEngine <--> JSONFile
    LLMModule <--> GeminiAPI
    WMModule <--> MediaWiki
```

---

## 3. Deep-Dive Module Breakdown

### 3.1 Entry Point & Server Lifecycle (`cmd/server/main.go`)

The entry point orchestrates the lifecycle of the entire server, from environment parsing to graceful process termination.

#### Key Functions & Flow:
1. **Custom Zero-Dependency `.env` Loader (`loadDotEnv`)**:
   Reads `.env` at boot, parsing key-value pairs while respecting existing OS-level environment variables and skipping comments (`#`). This eliminates unnecessary third-party package dependencies for environment management.
2. **Authors Config Initialization**:
   Loads the initial dataset from `authors.json` (or the path specified by the `AUTHORS_FILE` environment variable) and validates all entries.
3. **Google ADK Gemini Client Setup**:
   Initializes `llm.NewClient(apiKey, modelName)`. If `GOOGLE_API_KEY` is not provided, the server logs a warning and boots gracefully, allowing archive exploration features to remain fully functional while LLM endpoints return clear guidance.
4. **Wikimedia Discovery Engine Initialization**:
   Initializes `wikimedia.NewClient()`, establishing rate-limiting channels and in-memory caches.
5. **Chi Router Setup & Middlewares**:
   - `middleware.Logger`: Structured HTTP request logging.
   - `middleware.Recoverer`: Automatic panic recovery preventing server crashes.
   - `CORS Headers`: Global CORS support for seamless local and distributed web access.
   - `FileServer`: Serves static web assets from the `/web` directory.
6. **Graceful Shutdown**:
   Listens for OS signals (`SIGINT`, `SIGTERM`) on a buffered channel. When triggered, it stops accepting new requests and grants a 10-second context timeout for ongoing HTTP connections to complete cleanly before exiting.

---

### 3.2 Thread-Safe Storage & Configuration Engine (`internal/config/config.go`)

This module manages the in-memory representation of authors and their books, ensuring high concurrency safety across simultaneous read and write operations.

```mermaid
classDiagram
    class Book {
        +string Title
        +string CommonsURL
    }
    class Author {
        +string Name
        +string WikidataID
        +[]Book Books
    }
    class AuthorsConfig {
        -sync.RWMutex mu
        -string filePath
        +[]Author Authors
        +GetAuthors() []Author
        +FindAuthor(name string) *Author
        +SaveAuthor(author Author) error
    }
    AuthorsConfig "1" *-- "many" Author
    Author "1" *-- "many" Book
```

#### Core Data Structures:
- `Book`: Represents an authenticated literary work with a `Title` and `CommonsURL` (linking to a Wikimedia Commons category or file scan).
- `Author`: Represents a writer with their canonical `Name`, optional `WikidataID`, and a collection of `Books`.
- `AuthorsConfig`: Encapsulates a slice of `Author` instances protected by a read-write lock (`sync.RWMutex`) and tracks the persistence file path.

#### Key Operations:
- **`LoadAuthors(path string) (*AuthorsConfig, error)`**:
  Reads and parses the JSON file, performing deep validation:
  - Ensures at least one author exists.
  - Verifies no author has an empty name.
  - Verifies every author has at least one book.
  - Ensures all books have non-empty titles and valid `commons_url` fields.
- **`GetAuthors() []Author`**:
  Acquires an `RLock()`, creates an independent copy of the author slice, and safely returns it to avoid race conditions.
- **`FindAuthor(name string) *Author`**:
  Performs case-insensitive author lookups. Returns a defensive copy of the matched `Author` struct.
- **`SaveAuthor(author Author) error`**:
  Acquires an exclusive write lock (`Lock()`).
  - If the author already exists (case-insensitive name match), it merges new books without duplicates.
  - If new, appends the author to the catalog.
  - Automatically marshals the updated list with clean 2-space JSON formatting and writes it atomically back to disk (`authors.json`).
- **`FindBook(author *Author, title string) *Book`**:
  Implements a two-pass matching algorithm:
  1. *First Pass*: Exact case-insensitive match.
  2. *Second Pass*: Substring containment (either query is inside the book title or the book title is inside the query), forgiving user abbreviations or partial title mentions.

---

### 3.3 Deterministic Intent Detection Engine (`internal/intent/detect.go`)

One of the project's most significant innovations is its deterministic, rule-based intent router. Instead of delegating intent classification to a probabilistic LLM (which introduces latency, cost, and hallucination risks), user messages are analyzed through a deterministic matching engine.

```mermaid
graph TD
    Msg[User Message + Active Author] --> CheckKeywords{Contains Book-Request Keyword?}
    
    CheckKeywords -->|No| IntentChat[Intent: TypeChat\n→ Send to Google Gemini ADK]
    
    CheckKeywords -->|Yes| CheckTitle{Does message match any of Author's books?}
    
    CheckTitle -->|Yes Match Found| IntentRedirect[Intent: TypeRedirect\n→ Return Commons URL + BookTitle]
    CheckTitle -->|No Match Found| IntentClarify[Intent: TypeClarify\n→ Ask user which of the author's books they want]
```

#### Intent Types:
| Intent Type | Constant | Description |
| :--- | :--- | :--- |
| **`redirect`** | `TypeRedirect` | The user wants to read/download a specific book. Returns the verified Wikimedia Commons URL. |
| **`clarify`** | `TypeClarify` | The user expressed intent to read a book, but didn't specify which one. Lists the author's available catalog. |
| **`chat`** | `TypeChat` | The user is asking a conversational, biographical, or analytical question. Handled by the LLM. |

#### Keyword Heuristics Dictionary:
The package maintains an extensible list of intent trigger phrases:
- `"read the book"`, `"read this book"`, `"full text"`, `"download"`, `"link to"`
- `"where can i find"`, `"where can i read"`, `"original book"`, `"pdf"`, `"scan"`
- `"give me the book"`, `"access the book"`, `"open the book"`, `"view the book"`
- `"wikisource"`, `"show me the text"`, `"can i read"`, `"want to read"`

---

### 3.4 Google ADK & LLM Client Integration (`internal/llm/client.go` & `prompt.go`)

The LLM module integrates the **Google Agent Development Kit (ADK)** for Go (`google.golang.org/adk/v2`) and the Google GenAI SDK (`google.golang.org/genai`).

#### Architectural Elements:
1. **ADK Agent & In-Memory Runner**:
   For each conversational turn, an ephemeral, lightweight agent is created using `llmagent.New()`. The agent is wrapped in an in-memory session runner (`runner.NewInMemory()`), ensuring memory isolation between user sessions without leaking cross-talk.
2. **Context & Multi-Turn History Assembly**:
   Previous conversational history (roles `user` and `assistant`) is serialized cleanly into standard format, with the current question appended at the end.
3. **Resilient Retry & Backoff Engine**:
   External AI APIs can occasionally experience transient rate-limits (`429`) or capacity bottlenecks (`503 UNAVAILABLE` / `RESOURCE_EXHAUSTED`). The client implements exponential backoff retry logic:
   $$\text{Backoff} = 2^{\text{attempt}} \times 750\text{ ms}$$
   Retrying up to 3 times before returning an error.
4. **Scoped System Prompt Engineering (`prompt.go`)**:
   The prompt enforces strict boundaries to prevent hallucinations and off-topic drift:

```
You are a knowledgeable assistant discussing the writer <Author.Name> and their books: <BookList>.

Rules:
- Only discuss <Author.Name>, their life, themes, literary style, historical context, and the listed books.
- If asked about unrelated authors, topics, or general knowledge outside this scope, politely decline and redirect the conversation back to <Author.Name>.
- You do not have access to the full text of these books — answer based on your own general knowledge of the author and their work, and be upfront if you are uncertain about a specific detail.
- Do not fabricate specific quotes, page numbers, or plot details you are not confident about.
- If the user asks to read, download, or access the actual book, do not answer — this is handled separately by the system.
- Keep your responses informative, engaging, and concise.
- When discussing books, provide context about themes, characters, literary significance, and the author's intent where possible.
```

---

### 3.5 High-Performance Wikimedia Engine (`internal/wikimedia/client.go`)

The Wikimedia module queries **Wikimedia Commons** and **Wikisource** via their MediaWiki Action APIs (`/w/api.php`) to dynamically discover authors and digitized manuscripts.

```mermaid
sequenceDiagram
    autonumber
    participant UI as Web Frontend
    participant Server as Wikimedia Engine
    participant Cache as In-Memory Dual Cache
    participant Commons as Wikimedia Commons API
    participant Wikisource as Wikisource API

    UI->>Server: Discover "Category:Marathi-language_books"
    Server->>Cache: Check categoryCache (1hr TTL)
    alt Cache Hit
        Cache-->>Server: Return cached Author list
        Server-->>UI: Return 200 OK + Authors
    else Cache Miss
        Server->>Commons: Query Category Members (subcats & direct files)
        Commons-->>Server: JSON list of subcategories & file names
        Server->>Server: Filter blacklisted terms & normalize author names
        
        par 4-Worker Goroutine Pool
            Server->>Commons: Fetch direct PDF/DjVu files for subcat 1 (3.5s timeout)
            Server->>Commons: Fetch direct PDF/DjVu files for subcat 2 (3.5s timeout)
            Server->>Wikisource: Fetch author works from Wikisource for subcat 3
            Server->>Commons: Fetch direct PDF/DjVu files for subcat 4
        end
        
        Server->>Cache: Save to categoryCache & authorCache
        Server->>UI: Return 200 OK + Discovered Authors & Works
    end
```

#### Engineering Features:
1. **Strict Rate Limiting (`time.Tick(60 * time.Millisecond)`)**:
   Enforces a ceiling of ~16 requests per second, complying with Wikimedia's API policy and eliminating `429 Too Many Requests` HTTP errors.
2. **Compliant User-Agent Header**:
   Injects a dedicated identification header (`IndicLiteratureAssistant/1.0; contact: educational-research@example.com`) as mandated by the Wikimedia Foundation.
3. **Bounded Concurrency Worker Pool**:
   When exploring categories containing dozens of subcategories, the engine dispatches tasks to a bounded worker pool of 4 concurrent goroutines with a strict 3.5-second per-subcategory timeout. This prevents any single slow MediaWiki sub-query from stalling the request.
4. **Dual-Layer In-Memory TTL Cache**:
   - `categoryCache`: Caches full category queries for 1 hour.
   - `authorCache`: Caches individual author discovery results for 2 hours.
5. **Metadata Sanitization & Heuristic Filtering**:
   Raw Wikimedia titles often contain file extensions (`.djvu`, `.pdf`), namespace prefixes (`Index:`, `File:`, `Creator:`), or non-book media (e.g. photos of statues, stamps, tombstones, vessels). The engine uses comprehensive regexes and blacklists:
   - `cleanBookTitle()`: Strips namespaces, file extensions, and author name suffixes.
   - `isValidBookTitle()`: Filters out non-book items like photographs, monuments, audio clips, and library grant records.
   - `isExcludedCategory()`: Skips administrative categories like "Scanned in public libraries" or "Book covers".
6. **Language Aliasing**:
   Recognizes colloquial category names (e.g. "Sanskrit classics", "Marathi books", "Hindi literature") and maps them to their canonical MediaWiki category titles.

---

### 3.6 HTTP Handlers & API Orchestration (`internal/handlers/`)

The handler layer maps HTTP requests to core domain logic:

- **`AuthorsHandler` (`GET /api/authors`)**:
  Serializes the thread-safe in-memory authors catalog into JSON.
- **`DiscoverAuthorHandler` (`POST /api/authors/discover`)**:
  Unifies single author searches and category browsing:
  - If the query matches a category pattern (`IsCategoryQuery`), calls `BrowseCategory()`, saves discovered authors to local storage, and returns an array of authors.
  - If the author is already known locally, returns the cached copy instantly.
  - If unknown, performs multi-source discovery across Wikisource and Commons, writes the author to `authors.json`, and returns the newly cataloged author.
- **`CategoryExploreHandler` (`GET /api/categories/explore`)**:
  Exposes a direct endpoint to browse subcategories and files under any specified category query.
- **`ChatHandler` (`POST /api/chat`)**:
  Receives `{ author, message, history }`, executes `intent.Detect()`, and responds with either a redirect payload or the Gemini-generated textual answer.

---

## 4. Dataset Architecture & Pre-Cataloged Traditions (`authors.json`)

The project ships with an extensive, pre-populated knowledge catalog comprising over **100 authors** and **hundreds of digitized books** across major Indian literary traditions:

```json
{
  "authors": [
    {
      "name": "Rabindranath Tagore",
      "wikidata_id": "Q7241",
      "books": [
        {
          "title": "Gitanjali",
          "commons_url": "https://commons.wikimedia.org/wiki/Category:Gitanjali"
        },
        {
          "title": "Gora",
          "commons_url": "https://commons.wikimedia.org/wiki/Category:Gora_(novel)"
        }
      ]
    },
    {
      "name": "Premchand",
      "wikidata_id": "Q331351",
      "books": [
        {
          "title": "Godan",
          "commons_url": "https://commons.wikimedia.org/wiki/Category:Godan"
        },
        {
          "title": "Sevasadan",
          "commons_url": "https://commons.wikimedia.org/wiki/File:%E0%A4%B8%E0%A5%87%E0%A4%B5%E0%A4%BE%E0%A4%B8%E0%A4%A6%E0%A4%A8.djvu"
        }
      ]
    }
  ]
}
```

### Pre-Cataloged Literary Traditions:
1. **Sanskrit Classics**:
   - Vedavyasa (*Mahabharata*, *Bhagavad Gita*)
   - Kalidasa (*Abhijnanasakuntalam*, *Meghaduta*, *Kumarasambhava*, *Raghuvamsa*)
   - Bhaskara II (*Siddhanta-Siromani*, *Bijaganita*)
   - Amarakosha, Singabhupala, Vamana
2. **Bengali Renaissance**:
   - Rabindranath Tagore (*Gitanjali*, *Gora*, *The Home and the World*, *Chokher Bali*)
   - Bankim Chandra Chattopadhyay (*Anandamath*, *Kapalkundala*, *Rajmohan's Wife*, *Chandrasekhar*)
   - Sukumar Ray, Ishwar Chandra Vidyasagar
3. **Marathi Sahitya**:
   - Pandurang Sadashiv Sane (Sane Guruji) (*Shyamchi Aai*, *Astik*, *Aapan Sare Bhau*)
   - Keshav Sitaram Thackeray, Anant Sadashiv Altekar
   - Bhanu Kale, Bhaskar Girdhari, Devdatta Kadam, Bindumadhav Khire, Anil Gore
4. **Hindi & Urdu Literature**:
   - Munshi Premchand (*Godan*, *Nirmala*, *Rangbhoomi*, *Kafan*, *Karmabhoomi*, *Sevasadan*)
   - Mirza Ghalib (*Diwan-e-Ghalib*, LibriVox recordings)
   - Bharatendu Harishchandra, Ayodhya Prasad Upadhyay (Harioudh)

---

## 5. Frontend Architecture & UI/UX State Machine (`web/`)

The frontend is implemented in standard **Vanilla JavaScript (ES6+)**, **HTML5**, and **CSS3** with zero build-step overhead, providing lightning-fast load times and smooth rendering.

```mermaid
stateDiagram-v2
    [*] --> HeritagePortal : Page Load / Init

    state HeritagePortal {
        [*] --> DisplayTraditions
        DisplayTraditions --> BrowseCollection : Click Curated Chip
        DisplayTraditions --> OpenModal : Click "Explore & Add"
    }

    state AuthorWorkspace {
        [*] --> DisplayAuthorProfile
        DisplayAuthorProfile --> ClickThoughtStarter : Click Prompt Card
        DisplayAuthorProfile --> TypeCustomQuestion : Focus Input
    }

    state ActiveChat {
        [*] --> SendingQuery
        SendingQuery --> RenderAnswer : LLM Response
        SendingQuery --> RenderRedirect : Commons Book Link
    }

    HeritagePortal --> AuthorWorkspace : Select Author
    AuthorWorkspace --> ActiveChat : Submit Question
    ActiveChat --> HeritagePortal : Click Brand / Home Portal
    BrowseCollection --> AuthorWorkspace : Discovered & Cataloged
```

### Key Frontend Components:
1. **Wikimedia Heritage Portal (Home Landing View)**:
   - Displays aggregated catalog statistics (total authors cataloged, total digitized texts).
   - Features four tradition cards with author chips that allow single-click dialogue initiation.
   - Provides quick collection chips (*Marathi Sahitya*, *Bengali Writers*, *Hindi Literature*, *Sanskrit Classics*).
2. **Active Author Workspace**:
   - Dynamic monogram avatar seal.
   - Verified badge linking directly to the Wikimedia search portal.
   - Horizontally scrollable bookshelf showing all cataloged books with direct outbound links to Wikimedia Commons.
   - Three curated thought-starter chips per author (e.g. *Central themes*, *Literary style & context*, *Where to read the text*).
3. **Conversational Chat Area**:
   - Message bubbles with responsive metadata headers.
   - Built-in lightweight Markdown renderer (bold, italics, lists, paragraphs, links).
   - Animated typing indicator during LLM generation.
   - Direct manuscript redirection card with a gold badge, title preview, and one-click outbound link.
4. **Live Discovery Modal**:
   - Interactive search bar supporting author names or category URLs.
   - Category exploration view rendering newly discovered writers with their book counts.

---

## 6. End-to-End Execution & Sequence Flows

### 6.1 Conversational Chat Flow

```mermaid
sequenceDiagram
    autonumber
    actor User as User / Browser
    participant H_Chat as ChatHandler (/api/chat)
    participant Config as Config Store
    participant Intent as Intent Engine
    participant LLM as Google ADK Gemini Client
    participant Gemini as Google Gemini API

    User->>H_Chat: POST /api/chat {author: "Kalidasa", message: "What is the theme of Meghaduta?"}
    H_Chat->>Config: FindAuthor("Kalidasa")
    Config-->>H_Chat: Return Author details & books
    H_Chat->>Intent: Detect(message, author)
    Intent-->>H_Chat: Intent: TypeChat
    H_Chat->>LLM: BuildSystemPrompt(author) + Chat(ctx, prompt, history)
    LLM->>Gemini: Stream/Generate response via ADK Runner
    Gemini-->>LLM: Generated literary analysis
    LLM-->>H_Chat: String response
    H_Chat-->>User: 200 OK {type: "answer", content: "Meghaduta centers on themes of longing, nature as a messenger..."}
```

### 6.2 Book Request & Direct Redirection Flow

```mermaid
sequenceDiagram
    autonumber
    actor User as User / Browser
    participant H_Chat as ChatHandler (/api/chat)
    participant Config as Config Store
    participant Intent as Intent Engine

    User->>H_Chat: POST /api/chat {author: "Premchand", message: "Where can I read the full text of Godan?"}
    H_Chat->>Config: FindAuthor("Premchand")
    Config-->>H_Chat: Author details + books
    H_Chat->>Intent: Detect("Where can I read...", author)
    Note over Intent: Keyword 'read' matched + Book 'Godan' matched
    Intent-->>H_Chat: Intent: TypeRedirect {BookTitle: "Godan", CommonsURL: "https://commons.wikimedia.org/wiki/Category:Godan"}
    H_Chat-->>User: 200 OK {type: "redirect", content: "https://commons...", book_title: "Godan"}
    Note over User: Web client renders interactive Wikimedia Commons manuscript card
```

### 6.3 Dynamic Author & Category Discovery Flow

```mermaid
sequenceDiagram
    autonumber
    actor User as User / Browser
    participant H_Disc as DiscoverAuthorHandler (/api/authors/discover)
    participant WM as Wikimedia Engine
    participant MediaWiki as Wikimedia Commons & Wikisource
    participant Config as Config Store (authors.json)

    User->>H_Disc: POST /api/authors/discover {name: "Toruk Dutt"}
    H_Disc->>Config: FindAuthor("Toruk Dutt")
    alt Not in local storage
        H_Disc->>WM: SearchAuthor(ctx, "Toruk Dutt")
        WM->>MediaWiki: Query Wikisource Author & Commons Category
        MediaWiki-->>WM: Found works and scanned texts
        WM-->>H_Disc: Discovered Author struct with Books
        H_Disc->>Config: SaveAuthor(discoveredAuthor)
        Note over Config: Merges into memory + atomic write to authors.json
        H_Disc-->>User: 200 OK {author: {...}, cached: false}
    else Found locally
        H_Disc-->>User: 200 OK {author: {...}, cached: true}
    end
```

---

## 7. Concurrency, Performance & Rate Limiting Strategy

| Component | Concurrency / Rate Limiting Technique | Purpose |
| :--- | :--- | :--- |
| **In-Memory Store** | `sync.RWMutex` (Read-Write Lock) | Enables high-throughput concurrent readers (`RLock`) while strictly synchronizing catalog updates (`Lock`). |
| **Wikimedia Client** | `time.Tick(60ms)` Channel Ticker | Throttles outgoing HTTP calls to ≤16 req/sec, protecting against MediaWiki API rate limits. |
| **Subcategory Crawler** | Bounded Worker Pool (4 Goroutines) | Crawls author subcategories in parallel without spawning unbounded threads. |
| **Per-Item Timeout** | `context.WithTimeout(ctx, 3500ms)` | Prevents individual stalled MediaWiki network requests from blocking the overall client response. |
| **Dual TTL Cache** | Memory Maps with Mutex Guard | Reduces redundant Wikimedia API queries by caching category crawls (1h) and author queries (2h). |
| **LLM Resilience** | Exponential Backoff with Jitter | Mitigates transient `503` server load or `429` rate-limit errors from Google Gemini. |

---

## 8. Testing, Quality Assurance & Edge Case Handling

The project includes an automated test suite across all internal modules:

```bash
# Run standard test suite
go test -v ./internal/...

# Run race condition detector
go test -race -v ./internal/...
```

### Test Coverage Highlights:
- **`internal/config/config_test.go`**:
  - `TestSaveAuthor_Persistence`: Verifies creating a temporary JSON file, adding a new author, reading in-memory, reloading from disk, and validating full data integrity across reboots.
- **`internal/intent/detect_test.go`**:
  - `TestDetect_RedirectWithBookTitle`: Verifies redirect detection across various user phrasing ("Can I read X?", "Download X", "Where can I find the PDF of X?").
  - `TestDetect_ClarifyNoBookTitle`: Ensures ambiguous requests ("I want to read the book") trigger a clarification prompt listing available books.
  - `TestDetect_ChatIntent`: Tests that general biographical, analytical, or comparison questions correctly route to the LLM.
  - `TestDetect_CaseInsensitive`: Confirms case insensitivity across all queries.
- **`internal/wikimedia/client_test.go`**:
  - `TestCleanBookTitle`: Validates prefix, suffix, extension, and author-name stripping from raw MediaWiki titles.
  - `TestSearchAuthor_Live`: Live network integration test verifying real-time author discovery from Wikisource and Commons.

---

## 9. Deployment & Containerization (`Dockerfile`)

The application is containerized using a clean, multi-stage Dockerfile that produces a minimal, secure production image:

```dockerfile
# Stage 1: Build binary
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

# Stage 2: Production Alpine runtime
FROM alpine:3.19
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/server /app/server
COPY --from=builder /app/web /app/web
COPY --from=builder /app/authors.json /app/authors.json

ENV PORT=8080
EXPOSE 8080
CMD ["/app/server"]
```

### Deployment Advantages:
- **Zero CGO**: Statically compiled binary requiring no external C libraries.
- **Minimal Image Size**: Resulting Alpine image is under 40 MB.
- **Secure CA Certificates**: Pre-installed `ca-certificates` ensure secure TLS communication with Google Gemini and Wikimedia APIs.

---

## 10. Conclusion & Future Roadmap

The **Indic Literature Assistant** combines deterministic routing, high-performance web crawling, and state-of-the-art LLM prompting to create a reliable cultural preservation tool. By grounding conversational AI directly in verified public-domain archives from Wikimedia Commons and Wikisource, it eliminates hallucinations while making India's rich literary heritage accessible to a global audience.

### Future Roadmap:
- [ ] **Direct Wikisource Full-Text Ingestion**: Optional client-side reader displaying formatted text directly within the application.
- [ ] **Multilingual UI Localization**: Adding native script interfaces (Devanagari, Bengali, Gurmukhi, Tamil, Telugu).
- [ ] **Vector Semantic Search**: Supplementing keyword title matching with embedded vector similarity for ancient Sanskrit and regional terms.
- [ ] **Audio Manuscript Integration**: Direct streaming of LibriVox and Wikimedia Commons spoken literature recordings.
