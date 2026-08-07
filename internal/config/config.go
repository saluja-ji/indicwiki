// Package config takes care of loading, searching, and updating our local authors database.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Book holds the title and public digital archive link for a specific manuscript.
type Book struct {
	Title      string `json:"title"`
	CommonsURL string `json:"commons_url"`
}

// Author represents a writer along with their collection of digitized works.
type Author struct {
	Name       string `json:"name"`
	WikidataID string `json:"wikidata_id,omitempty"`
	Books      []Book `json:"books"`
}

// AuthorsConfig manages the overall list of authors with thread-safe access and file saving capabilities.
type AuthorsConfig struct {
	mu       sync.RWMutex
	filePath string
	Authors  []Author `json:"authors"`
}

// LoadAuthors reads our authors JSON file and ensures all entries are valid and non-empty.
func LoadAuthors(path string) (*AuthorsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read authors file %q: %w", path, err)
	}

	var cfg AuthorsConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse authors file %q: %w", path, err)
	}
	cfg.filePath = path

	if len(cfg.Authors) == 0 {
		return nil, fmt.Errorf("authors file %q contains no authors", path)
	}

	// Double check that every author has a name and at least one cataloged work
	for i, a := range cfg.Authors {
		if strings.TrimSpace(a.Name) == "" {
			return nil, fmt.Errorf("author at index %d has an empty name", i)
		}
		if len(a.Books) == 0 {
			return nil, fmt.Errorf("author %q has no books listed", a.Name)
		}
		for j, b := range a.Books {
			if strings.TrimSpace(b.Title) == "" {
				return nil, fmt.Errorf("author %q: book at index %d has an empty title", a.Name, j)
			}
			if strings.TrimSpace(b.CommonsURL) == "" {
				return nil, fmt.Errorf("author %q: book %q has an empty commons_url", a.Name, b.Title)
			}
		}
	}

	return &cfg, nil
}

// GetAuthors safely returns a fresh copy of all authors currently in memory.
func (c *AuthorsConfig) GetAuthors() []Author {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]Author, len(c.Authors))
	copy(result, c.Authors)
	return result
}

// FindAuthor looks up a writer by name (ignoring case differences). Returns nil if we don't have them yet.
func (c *AuthorsConfig) FindAuthor(name string) *Author {
	c.mu.RLock()
	defer c.mu.RUnlock()

	lower := strings.ToLower(strings.TrimSpace(name))
	for i := range c.Authors {
		if strings.ToLower(c.Authors[i].Name) == lower {
			// Pass back a defensive copy so concurrent callers can read safely
			cp := c.Authors[i]
			return &cp
		}
	}
	return nil
}

// SaveAuthor inserts a new writer or updates existing book lists, then flushes changes down to authors.json.
func (c *AuthorsConfig) SaveAuthor(author Author) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	author.Name = strings.TrimSpace(author.Name)
	if author.Name == "" {
		return fmt.Errorf("author name cannot be empty")
	}
	if len(author.Books) == 0 {
		return fmt.Errorf("author %q must have at least one book", author.Name)
	}

	lower := strings.ToLower(author.Name)
	foundIdx := -1
	for i := range c.Authors {
		if strings.ToLower(c.Authors[i].Name) == lower {
			foundIdx = i
			break
		}
	}

	if foundIdx >= 0 {
		// Merge new works into the author's list without creating duplicates
		existingMap := make(map[string]bool)
		for _, b := range c.Authors[foundIdx].Books {
			existingMap[strings.ToLower(b.Title)] = true
		}
		for _, b := range author.Books {
			if !existingMap[strings.ToLower(b.Title)] {
				c.Authors[foundIdx].Books = append(c.Authors[foundIdx].Books, b)
				existingMap[strings.ToLower(b.Title)] = true
			}
		}
	} else {
		// Add as a brand new author
		c.Authors = append(c.Authors, author)
	}

	// Save updated catalog to disk so changes persist across server restarts
	if c.filePath != "" {
		outData, err := json.MarshalIndent(struct {
			Authors []Author `json:"authors"`
		}{
			Authors: c.Authors,
		}, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal authors: %w", err)
		}
		if err := os.WriteFile(c.filePath, outData, 0644); err != nil {
			return fmt.Errorf("failed to write authors file %q: %w", c.filePath, err)
		}
	}

	return nil
}

// FindBook looks for a specific book title under an author. It's smart enough to try exact matches first,
// then falls back to flexible substring matching so minor typos or partial titles still work.
func FindBook(author *Author, title string) *Book {
	lower := strings.ToLower(strings.TrimSpace(title))
	if lower == "" || author == nil {
		return nil
	}

	// Try an exact match first (case-insensitive)
	for i := range author.Books {
		if strings.ToLower(author.Books[i].Title) == lower {
			return &author.Books[i]
		}
	}

	// Fall back to fuzzy substring matching — either query inside title or title inside query
	for i := range author.Books {
		bookLower := strings.ToLower(author.Books[i].Title)
		if strings.Contains(bookLower, lower) || strings.Contains(lower, bookLower) {
			return &author.Books[i]
		}
	}

	return nil
}
