// Package llm provides our Google Gemini API wrapper and system prompt generator
// for engaging in scoped literary conversations.
package llm

import (
	"fmt"
	"strings"

	"github.com/pushpit-saluja/indic-lit-assistant/internal/config"
)

// BuildSystemPrompt crafts a focused system instruction for the selected author.
// This keeps Gemini focused strictly on the writer's life, literary style, and catalog,
// while gracefully declining off-topic questions.
func BuildSystemPrompt(author *config.Author) string {
	titles := make([]string, len(author.Books))
	for i, b := range author.Books {
		titles[i] = fmt.Sprintf("\"%s\"", b.Title)
	}
	bookList := strings.Join(titles, ", ")

	return fmt.Sprintf(`You are a knowledgeable assistant discussing the writer %s and their books: %s.

Rules:
- Only discuss %s, their life, themes, literary style, historical context, and the listed books.
- If asked about unrelated authors, topics, or general knowledge outside this scope, politely decline and redirect the conversation back to %s.
- You do not have access to the full text of these books — answer based on your own general knowledge of the author and their work, and be upfront if you are uncertain about a specific detail.
- Do not fabricate specific quotes, page numbers, or plot details you are not confident about.
- If the user asks to read, download, or access the actual book, do not answer — this is handled separately by the system.
- Keep your responses informative, engaging, and concise.
- When discussing books, provide context about themes, characters, literary significance, and the author's intent where possible.`,
		author.Name, bookList, author.Name, author.Name)
}
