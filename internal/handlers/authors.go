// Package handlers provides the HTTP request handlers for the Indic Literature Assistant API.
package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/pushpit-saluja/indic-lit-assistant/internal/config"
	"github.com/pushpit-saluja/indic-lit-assistant/internal/wikimedia"
)

// AuthorsHandler responds to GET /api/authors by returning our full catalog of authors and their books.
type AuthorsHandler struct {
	Config *config.AuthorsConfig
}

type authorResponse struct {
	Name  string         `json:"name"`
	Books []bookResponse `json:"books"`
}

type bookResponse struct {
	Title      string `json:"title"`
	CommonsURL string `json:"commons_url"`
}

func (h *AuthorsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authorsList := h.Config.GetAuthors()
	authors := make([]authorResponse, len(authorsList))
	for i, a := range authorsList {
		books := make([]bookResponse, len(a.Books))
		for j, b := range a.Books {
			books[j] = bookResponse{
				Title:      b.Title,
				CommonsURL: b.CommonsURL,
			}
		}
		authors[i] = authorResponse{
			Name:  a.Name,
			Books: books,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"authors": authors,
	})
}

// DiscoverAuthorHandler handles POST /api/authors/discover to look up or fetch authors dynamically.
type DiscoverAuthorHandler struct {
	Config          *config.AuthorsConfig
	WikimediaClient *wikimedia.Client
}

type discoverRequest struct {
	Name string `json:"name"`
}

type discoverResponse struct {
	Author     *authorResponse  `json:"author,omitempty"`
	Authors    []authorResponse `json:"authors,omitempty"`
	IsCategory bool             `json:"is_category,omitempty"`
	Cached     bool             `json:"cached"`
	Error      string           `json:"error,omitempty"`
}

func (h *DiscoverAuthorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req discoverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(discoverResponse{Error: "Invalid request payload"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(discoverResponse{Error: "Author name or Category URL cannot be empty"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	// 1. Check if the user is asking to browse a full category (like Marathi literature or Sanskrit texts)
	if wikimedia.IsCategoryQuery(req.Name) {
		log.Printf("Browsing Wikimedia category: %s", req.Name)
		discoveredAuthors, err := h.WikimediaClient.BrowseCategory(ctx, req.Name)
		if err != nil {
			log.Printf("Category browsing failed for '%s': %v", req.Name, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(discoverResponse{
				Error: "Could not find authors under collection '" + req.Name + "'. Please check the query or try another category.",
			})
			return
		}

		// Save newly discovered authors so they're available locally next time
		for _, a := range discoveredAuthors {
			_ = h.Config.SaveAuthor(a)
		}

		var resList []authorResponse
		for _, a := range discoveredAuthors {
			var bks []bookResponse
			for _, b := range a.Books {
				bks = append(bks, bookResponse{
					Title:      b.Title,
					CommonsURL: b.CommonsURL,
				})
			}
			resList = append(resList, authorResponse{
				Name:  a.Name,
				Books: bks,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(discoverResponse{
			Authors:    resList,
			IsCategory: true,
			Cached:     false,
		})
		return
	}

	// 2. See if we already have this author saved locally in our database
	if existing := h.Config.FindAuthor(req.Name); existing != nil {
		books := make([]bookResponse, len(existing.Books))
		for i, b := range existing.Books {
			books[i] = bookResponse{
				Title:      b.Title,
				CommonsURL: b.CommonsURL,
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(discoverResponse{
			Author: &authorResponse{
				Name:  existing.Name,
				Books: books,
			},
			Cached: true,
		})
		return
	}

	// 3. Perform a live discovery search across Wikimedia Commons & Wikisource
	log.Printf("Discovering author '%s' via Wikimedia Commons & Wikisource APIs...", req.Name)
	discovered, err := h.WikimediaClient.SearchAuthor(ctx, req.Name)
	if err != nil {
		log.Printf("Wikimedia discovery failed for '%s': %v", req.Name, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(discoverResponse{
			Error: "Could not find literary works for '" + req.Name + "' on Wikimedia Commons or Wikisource. Please check the spelling or try another author.",
		})
		return
	}

	// 4. Save newly discovered author to disk and memory for future requests
	if err := h.Config.SaveAuthor(*discovered); err != nil {
		log.Printf("Failed to persist newly discovered author '%s': %v", discovered.Name, err)
	} else {
		log.Printf("Successfully saved new author '%s' with %d books to local storage", discovered.Name, len(discovered.Books))
	}

	books := make([]bookResponse, len(discovered.Books))
	for i, b := range discovered.Books {
		books[i] = bookResponse{
			Title:      b.Title,
			CommonsURL: b.CommonsURL,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(discoverResponse{
		Author: &authorResponse{
			Name:  discovered.Name,
			Books: books,
		},
		Cached: false,
	})
}

// CategoryExploreHandler lets users explore categories directly via GET /api/categories/explore.
type CategoryExploreHandler struct {
	WikimediaClient *wikimedia.Client
}

func (h *CategoryExploreHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	categoryQuery := r.URL.Query().Get("category")
	if categoryQuery == "" {
		categoryQuery = "Category:Marathi-language_books"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	authors, err := h.WikimediaClient.BrowseCategory(ctx, categoryQuery)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	var resList []authorResponse
	for _, a := range authors {
		var bks []bookResponse
		for _, b := range a.Books {
			bks = append(bks, bookResponse{
				Title:      b.Title,
				CommonsURL: b.CommonsURL,
			})
		}
		resList = append(resList, authorResponse{
			Name:  a.Name,
			Books: bks,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"category": categoryQuery,
		"authors":  resList,
	})
}
