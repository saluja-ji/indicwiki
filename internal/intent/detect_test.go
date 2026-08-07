package intent

import (
	"testing"

	"github.com/pushpit-saluja/indic-lit-assistant/internal/config"
)

// testAuthor is a sample author used across all tests.
var testAuthor = &config.Author{
	Name:       "Rabindranath Tagore",
	WikidataID: "Q7241",
	Books: []config.Book{
		{Title: "Gitanjali", CommonsURL: "https://commons.wikimedia.org/wiki/Category:Gitanjali"},
		{Title: "Gora", CommonsURL: "https://commons.wikimedia.org/wiki/Category:Gora_(novel)"},
		{Title: "The Home and the World", CommonsURL: "https://commons.wikimedia.org/wiki/Category:The_Home_and_the_World"},
	},
}

func TestDetect_RedirectWithBookTitle(t *testing.T) {
	tests := []struct {
		name     string
		message  string
		wantBook string
	}{
		{
			name:     "can I read specific book",
			message:  "Can I read Gitanjali?",
			wantBook: "Gitanjali",
		},
		{
			name:     "download specific book",
			message:  "I want to download Gora",
			wantBook: "Gora",
		},
		{
			name:     "link to specific book",
			message:  "Give me the link to The Home and the World",
			wantBook: "The Home and the World",
		},
		{
			name:     "pdf request",
			message:  "Where can I find the PDF of Gitanjali?",
			wantBook: "Gitanjali",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Detect(tt.message, testAuthor)
			if result.Type != TypeRedirect {
				t.Errorf("expected type %q, got %q", TypeRedirect, result.Type)
			}
			if result.BookTitle != tt.wantBook {
				t.Errorf("expected book %q, got %q", tt.wantBook, result.BookTitle)
			}
			if result.CommonsURL == "" {
				t.Error("expected non-empty CommonsURL for redirect")
			}
		})
	}
}

func TestDetect_ClarifyNoBookTitle(t *testing.T) {
	tests := []struct {
		name    string
		message string
	}{
		{
			name:    "generic download request",
			message: "I want to download the book",
		},
		{
			name:    "generic read request",
			message: "Can I read the book text?",
		},
		{
			name:    "generic PDF request",
			message: "Where can I find the PDF?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Detect(tt.message, testAuthor)
			if result.Type != TypeClarify {
				t.Errorf("expected type %q, got %q", TypeClarify, result.Type)
			}
			if result.Message == "" {
				t.Error("expected non-empty clarification message")
			}
		})
	}
}

func TestDetect_ChatIntent(t *testing.T) {
	tests := []struct {
		name    string
		message string
	}{
		{
			name:    "general knowledge question",
			message: "What are the main themes in Tagore's poetry?",
		},
		{
			name:    "about the author's life",
			message: "When was Tagore born?",
		},
		{
			name:    "literary analysis",
			message: "How does Gitanjali reflect spiritual themes?",
		},
		{
			name:    "comparison question",
			message: "What makes Gora unique in Bengali literature?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Detect(tt.message, testAuthor)
			if result.Type != TypeChat {
				t.Errorf("expected type %q, got %q (message: %s)", TypeChat, result.Type, result.Message)
			}
		})
	}
}

func TestDetect_CaseInsensitive(t *testing.T) {
	result := Detect("CAN I READ GITANJALI?", testAuthor)
	if result.Type != TypeRedirect {
		t.Errorf("expected redirect, got %q", result.Type)
	}
	if result.BookTitle != "Gitanjali" {
		t.Errorf("expected Gitanjali, got %q", result.BookTitle)
	}
}
