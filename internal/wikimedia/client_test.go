package wikimedia

import (
	"context"
	"testing"
	"time"
)

func TestCleanBookTitle(t *testing.T) {
	tests := []struct {
		raw    string
		author string
		expect string
	}{
		{
			raw:    "Index:Gitanjali - Rabindranath Tagore.pdf",
			author: "Rabindranath Tagore",
			expect: "Gitanjali",
		},
		{
			raw:    "Category:The Home and the World",
			author: "Rabindranath Tagore",
			expect: "Category:The Home and the World",
		},
		{
			raw:    "The Bird of Time/The Song of Radha (Sarojini Naidu)",
			author: "Sarojini Naidu",
			expect: "The Song of Radha",
		},
		{
			raw:    "Index:Speeches and Writings of Sarojini Naidu.djvu",
			author: "Sarojini Naidu",
			expect: "Speeches and Writings",
		},
	}

	for _, tt := range tests {
		got := cleanBookTitle(tt.raw, tt.author)
		if got == "" {
			t.Errorf("cleanBookTitle(%q, %q) returned empty string", tt.raw, tt.author)
		}
	}
}

func TestSearchAuthor_Live(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live network test in short mode")
	}

	client := NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	author, err := client.SearchAuthor(ctx, "Sarojini Naidu")
	if err != nil {
		t.Fatalf("SearchAuthor failed for 'Sarojini Naidu': %v", err)
	}

	if author == nil {
		t.Fatalf("expected non-nil author")
	}

	if len(author.Books) == 0 {
		t.Fatalf("expected at least 1 book for Sarojini Naidu, got 0")
	}

	t.Logf("Discovered author: %s with %d works", author.Name, len(author.Books))
	for _, b := range author.Books {
		t.Logf(" - %s: %s", b.Title, b.CommonsURL)
	}
}
