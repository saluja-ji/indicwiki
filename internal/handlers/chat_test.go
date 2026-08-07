package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pushpit-saluja/indic-lit-assistant/internal/config"
)

func TestChatHandler_RedirectAndClarify(t *testing.T) {
	cfg := &config.AuthorsConfig{
		Authors: []config.Author{
			{
				Name: "Rabindranath Tagore",
				Books: []config.Book{
					{Title: "Gitanjali", CommonsURL: "https://commons.wikimedia.org/wiki/Category:Gitanjali"},
				},
			},
		},
	}

	handler := &ChatHandler{
		Config: cfg,
	}

	t.Run("Redirect intent", func(t *testing.T) {
		reqBody, _ := json.Marshal(map[string]interface{}{
			"author":  "Rabindranath Tagore",
			"message": "Where can I read Gitanjali?",
		})

		req := httptest.NewRequest(http.MethodPost, "/api/chat", bytes.NewReader(reqBody))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp map[string]interface{}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode JSON: %v", err)
		}

		if resp["type"] != "redirect" {
			t.Errorf("expected type 'redirect', got '%v'", resp["type"])
		}
		if resp["content"] != "https://commons.wikimedia.org/wiki/Category:Gitanjali" {
			t.Errorf("expected content URL, got '%v'", resp["content"])
		}
		if resp["reply"] == "" {
			t.Errorf("expected non-empty reply field for compatibility")
		}
	})

	t.Run("Clarify intent", func(t *testing.T) {
		reqBody, _ := json.Marshal(map[string]interface{}{
			"author":  "Rabindranath Tagore",
			"message": "I want to read the book",
		})

		req := httptest.NewRequest(http.MethodPost, "/api/chat", bytes.NewReader(reqBody))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp map[string]interface{}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode JSON: %v", err)
		}

		if resp["type"] != "clarify" {
			t.Errorf("expected type 'clarify', got '%v'", resp["type"])
		}
		if resp["content"] == "" {
			t.Errorf("expected non-empty content for clarify intent")
		}
	})
}
