// Command server runs the Indic Literature Assistant web application.
package main

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/saluja-ji/indicwiki/internal/config"
	"github.com/saluja-ji/indicwiki/internal/handlers"
	"github.com/saluja-ji/indicwiki/internal/llm"
	"github.com/saluja-ji/indicwiki/internal/wikimedia"
)

// loadDotEnv reads KEY=VALUE pairs from path, never overriding variables already set in the environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
	if err := sc.Err(); err != nil {
		log.Printf("reading %s: %v", path, err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	loadDotEnv(".env")

	port := getenv("PORT", "8080")
	authorsFile := getenv("AUTHORS_FILE", "authors.json")
	model := getenv("GEMINI_MODEL", "gemini-3.5-flash")

	cfg, err := config.LoadAuthors(authorsFile)
	if err != nil {
		log.Fatalf("loading authors: %v", err)
	}

	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		log.Println("WARNING: GOOGLE_API_KEY is not set; chat answers will be unavailable, archive exploration still works")
	}
	llmClient := llm.NewClient(apiKey, model)
	wm := wikimedia.NewClient()

	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer, cors)

	r.Method(http.MethodGet, "/api/authors", &handlers.AuthorsHandler{Config: cfg})
	r.Method(http.MethodPost, "/api/authors/discover", &handlers.DiscoverAuthorHandler{Config: cfg, WikimediaClient: wm})
	r.Method(http.MethodGet, "/api/categories/explore", &handlers.CategoryExploreHandler{WikimediaClient: wm})
	r.Method(http.MethodPost, "/api/chat", &handlers.ChatHandler{Config: cfg, LLMClient: llmClient})
	r.Handle("/*", http.FileServer(http.Dir("web")))

	srv := &http.Server{Addr: ":" + port, Handler: r, ReadHeaderTimeout: 10 * time.Second}

	go func() {
		log.Printf("listening on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
