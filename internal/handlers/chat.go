package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/pushpit-saluja/indic-lit-assistant/internal/config"
	"github.com/pushpit-saluja/indic-lit-assistant/internal/intent"
	"github.com/pushpit-saluja/indic-lit-assistant/internal/llm"
)

// ChatHandler handles incoming POST /api/chat requests, routing book requests to archive links and sending literary questions to Gemini.
type ChatHandler struct {
	Config    *config.AuthorsConfig
	LLMClient *llm.Client
}

// chatRequest represents the incoming JSON body from the web client.
type chatRequest struct {
	Author  string        `json:"author"`
	Message string        `json:"message"`
	History []llm.Message `json:"history"`
}

// chatResponse formats our response back to the user, supporting answers, redirects, and clarification prompts.
type chatResponse struct {
	Type        string `json:"type"`                   // "answer", "redirect", or "clarify"
	Content     string `json:"content"`                // LLM text, URL, or clarification
	BookTitle   string `json:"book_title,omitempty"`   // Set for redirect responses
	Reply       string `json:"reply,omitempty"`        // Content alias for frontend compatibility
	RedirectURL string `json:"redirect_url,omitempty"` // URL alias for redirect responses
}

// ServeHTTP processes user messages, detects user intent, and returns appropriate AI or archive responses.
func (h *ChatHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if req.Author == "" {
		writeError(w, http.StatusBadRequest, "Missing 'author' field")
		return
	}
	if req.Message == "" {
		writeError(w, http.StatusBadRequest, "Missing 'message' field")
		return
	}

	// Make sure the selected author exists in our database
	author := h.Config.FindAuthor(req.Author)
	if author == nil {
		writeError(w, http.StatusBadRequest,
			"Unknown author: "+req.Author+". Please select an author from the available list.")
		return
	}

	// Step 1: Run fast, rule-based intent detection without calling the LLM
	result := intent.Detect(req.Message, author)

	switch result.Type {
	case intent.TypeRedirect:
		writeJSON(w, chatResponse{
			Type:        "redirect",
			Content:     result.CommonsURL,
			BookTitle:   result.BookTitle,
			Reply:       result.Message,
			RedirectURL: result.CommonsURL,
		})
		return

	case intent.TypeClarify:
		writeJSON(w, chatResponse{
			Type:    "clarify",
			Content: result.Message,
			Reply:   result.Message,
		})
		return

	case intent.TypeChat:
		// Step 2: Build a customized system prompt and query the Gemini LLM
		systemPrompt := llm.BuildSystemPrompt(author)

		// Include previous chat turns so Gemini has context of the conversation
		allMessages := make([]llm.Message, len(req.History), len(req.History)+1)
		copy(allMessages, req.History)
		allMessages = append(allMessages, llm.Message{
			Role:    "user",
			Content: req.Message,
		})

		response, err := h.LLMClient.Chat(r.Context(), systemPrompt, allMessages)
		if err != nil {
			log.Printf("LLM error: %v", err)
			writeError(w, http.StatusInternalServerError,
				"I'm having trouble generating a response right now. Please try again.")
			return
		}

		writeJSON(w, chatResponse{
			Type:    "answer",
			Content: response,
			Reply:   response,
		})
		return

	default:
		writeError(w, http.StatusInternalServerError, "Unexpected intent type")
	}
}

// writeJSON formats and sends a 200 OK JSON response.
func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// writeError formats and sends a JSON error payload with the given status code.
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
