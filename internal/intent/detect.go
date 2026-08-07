// Package intent provides smart rule-based intent detection for incoming chat messages.
// It figures out whether someone is asking to open/read a specific text (redirect),
// needs clarification on which book they want, or is asking a conversational question for the LLM.
package intent

import (
	"fmt"
	"strings"

	"github.com/pushpit-saluja/indic-lit-assistant/internal/config"
)

// Supported intent types
const (
	TypeRedirect = "redirect"
	TypeClarify  = "clarify"
	TypeChat     = "chat"
)

// Result holds the outcome of our intent detection check.
type Result struct {
	Type       string `json:"type"`
	BookTitle  string `json:"book_title,omitempty"`
	CommonsURL string `json:"commons_url,omitempty"`
	Message    string `json:"message,omitempty"`
}

// Common phrases that signal a user wants to read or download an actual manuscript.
var bookRequestKeywords = []string{
	"read the book",
	"read this book",
	"full text",
	"download",
	"link to",
	"where can i find",
	"where can i read",
	"original book",
	"pdf",
	"scan",
	"give me the book",
	"access the book",
	"open the book",
	"view the book",
	"get the book",
	"book link",
	"wikisource",
	"find the text",
	"can i read",
	"want to read",
	"i want to read",
	"read it",
	"show me the text",
	"actual text",
	"book text",
}

// Detect inspects a user's message alongside the active author to decide how to respond.
//
// How it works:
//  1. Check if the message contains book access keywords (like "read", "download", "pdf").
//  2. If it does, see if we can match a specific book title from the author's catalog.
//     - Match found -> redirect directly to the verified archive link.
//     - No title specified -> ask the user which book they're looking for.
//  3. If no access keywords match -> route to the LLM for a conversation.
func Detect(message string, author *config.Author) Result {
	lower := strings.ToLower(strings.TrimSpace(message))

	if !containsBookRequestKeyword(lower) {
		return Result{Type: TypeChat}
	}

	// We caught a book request keyword! Now let's try to match a specific book title.
	for _, book := range author.Books {
		bookLower := strings.ToLower(book.Title)
		if strings.Contains(lower, bookLower) {
			return Result{
				Type:       TypeRedirect,
				BookTitle:  book.Title,
				CommonsURL: book.CommonsURL,
				Message:    fmt.Sprintf("📖 You can find \"%s\" on Wikimedia Commons.", book.Title),
			}
		}
	}

	// The user asked to read a book, but didn't specify which one — let's ask for clarification.
	titles := make([]string, len(author.Books))
	for i, b := range author.Books {
		titles[i] = b.Title
	}
	return Result{
		Type: TypeClarify,
		Message: fmt.Sprintf(
			"Which of %s's books are you looking for? Available: %s",
			author.Name,
			strings.Join(titles, ", "),
		),
	}
}

// Helper function to check if any of our trigger phrases appear in the lowercased message.
func containsBookRequestKeyword(lower string) bool {
	for _, kw := range bookRequestKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
