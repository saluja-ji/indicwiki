package llm

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
)

// Message represents a single chat turn (who spoke and what they said).
type Message struct {
	Role    string `json:"role"`    // "user" or "assistant"
	Content string `json:"content"`
}

// Client handles sending queries to Google Gemini using the Google ADK runner.
type Client struct {
	apiKey    string
	modelName string
}

// NewClient sets up a fresh LLM client with your API key and preferred Gemini model.
func NewClient(apiKey string, modelName string) *Client {
	if modelName == "" {
		modelName = "gemini-3.5-flash"
	}
	return &Client{
		apiKey:    apiKey,
		modelName: modelName,
	}
}

// Chat sends a message to Gemini along with conversation history, automatically retrying if the API is briefly busy.
func (c *Client) Chat(ctx context.Context, systemPrompt string, messages []Message) (string, error) {
	maxRetries := 3
	var lastErr error

	// Fail fast if Gemini hangs instead of leaving the user waiting indefinitely
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<attempt) * 750 * time.Millisecond
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(backoff):
			}
		}

		resp, err := c.doChat(ctx, systemPrompt, messages)
		if err == nil {
			return resp, nil
		}

		lastErr = err
		errStr := err.Error()
		// Automatically retry if Gemini API is temporarily overloaded or rate limited
		if strings.Contains(errStr, "503") || strings.Contains(errStr, "429") || strings.Contains(errStr, "UNAVAILABLE") || strings.Contains(errStr, "RESOURCE_EXHAUSTED") {
			continue
		}
		// Give up immediately on non-retryable errors (e.g. invalid API key)
		return "", err
	}

	return "", fmt.Errorf("after %d attempts: %w", maxRetries, lastErr)
}

func (c *Client) doChat(ctx context.Context, systemPrompt string, messages []Message) (string, error) {
	// Instantiate the Gemini model via Google ADK
	mdl, err := gemini.NewModel(ctx, c.modelName, &genai.ClientConfig{
		APIKey:  c.apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create Gemini model: %w", err)
	}

	// Create a conversation agent pre-loaded with our author system instructions
	agentInstance, err := llmagent.New(llmagent.Config{
		Name:        "indic-lit-assistant",
		Description: "An assistant for discussing Indic literature authors and their works",
		Instruction: systemPrompt,
		Model:       mdl,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create agent: %w", err)
	}

	// Set up an isolated in-memory runner for this chat session
	r, err := runner.NewInMemory("indic-lit-app", agentInstance)
	if err != nil {
		return "", fmt.Errorf("failed to create runner: %w", err)
	}

	// Format previous messages into a clear context prompt for Gemini
	var userText strings.Builder
	if len(messages) > 1 {
		userText.WriteString("Previous conversation:\n")
		for _, msg := range messages[:len(messages)-1] {
			if msg.Role == "user" {
				userText.WriteString(fmt.Sprintf("User: %s\n", msg.Content))
			} else {
				userText.WriteString(fmt.Sprintf("Assistant: %s\n", msg.Content))
			}
		}
		userText.WriteString("\nCurrent question:\n")
	}
	if len(messages) > 0 {
		userText.WriteString(messages[len(messages)-1].Content)
	}

	if userText.Len() == 0 {
		return "", fmt.Errorf("no user message provided")
	}

	userContent := &genai.Content{
		Role: "user",
		Parts: []*genai.Part{
			genai.NewPartFromText(userText.String()),
		},
	}

	// Execute the agent turn and stream back text response parts
	var responseText strings.Builder
	for event, err := range r.Run(ctx, "default-user", "default-session", userContent, agent.RunConfig{}) {
		if err != nil {
			return "", fmt.Errorf("agent error: %w", err)
		}
		if event == nil {
			continue
		}
		if event.Author == "user" {
			continue
		}
		if event.LLMResponse.Content != nil {
			for _, part := range event.LLMResponse.Content.Parts {
				if part.Text != "" {
					responseText.WriteString(part.Text)
				}
			}
		}
	}

	result := strings.TrimSpace(responseText.String())
	if result == "" {
		return "I'm sorry, I wasn't able to generate a response. Please try rephrasing your question.", nil
	}

	return result, nil
}
