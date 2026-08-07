package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAuthor_Persistence(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_authors.json")

	initialJSON := `{
  "authors": [
    {
      "name": "Rabindranath Tagore",
      "books": [
        {"title": "Gitanjali", "commons_url": "https://commons.wikimedia.org/wiki/Category:Gitanjali"}
      ]
    }
  ]
}`
	if err := os.WriteFile(testFile, []byte(initialJSON), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	cfg, err := LoadAuthors(testFile)
	if err != nil {
		t.Fatalf("LoadAuthors failed: %v", err)
	}

	// Add new author
	newAuthor := Author{
		Name: "Sarojini Naidu",
		Books: []Book{
			{Title: "The Golden Threshold", CommonsURL: "https://en.wikisource.org/wiki/The_Golden_Threshold"},
		},
	}

	if err := cfg.SaveAuthor(newAuthor); err != nil {
		t.Fatalf("SaveAuthor failed: %v", err)
	}

	// Verify in-memory lookup
	found := cfg.FindAuthor("sarojini naidu")
	if found == nil {
		t.Fatalf("expected to find 'sarojini naidu' in memory, got nil")
	}
	if len(found.Books) != 1 || found.Books[0].Title != "The Golden Threshold" {
		t.Fatalf("unexpected books: %+v", found.Books)
	}

	// Reload from file to verify persistence
	reloaded, err := LoadAuthors(testFile)
	if err != nil {
		t.Fatalf("reloading authors failed: %v", err)
	}
	if len(reloaded.Authors) != 2 {
		t.Fatalf("expected 2 authors in persisted file, got %d", len(reloaded.Authors))
	}
	reloadedAuthor := reloaded.FindAuthor("Sarojini Naidu")
	if reloadedAuthor == nil {
		t.Fatalf("expected 'Sarojini Naidu' in reloaded config, got nil")
	}
}
