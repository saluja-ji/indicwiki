// Package wikimedia connects our application to Wikimedia Commons and Wikisource APIs, fetching author profiles and public domain texts in real time with built-in caching and rate limiting.
package wikimedia

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/saluja-ji/indicwiki/internal/config"
)

// Client manages HTTP requests to Wikimedia Commons and Wikisource, ensuring we stay within API rate limits and cache results for speed.
type Client struct {
	httpClient    *http.Client
	userAgent     string
	rateLimiter   <-chan time.Time
	cacheMu       sync.RWMutex
	categoryCache map[string]cachedCategory
	authorCache   map[string]cachedAuthor
}

type cachedCategory struct {
	authors []config.Author
	expiry  time.Time
}

type cachedAuthor struct {
	author *config.Author
	expiry time.Time
}

// NewClient initializes a fresh Wikimedia client with comfortable timeouts, rate limiting, and in-memory caches.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		// Wikimedia API requires a descriptive User-Agent header with contact/app info so requests aren't throttled
		userAgent:     "IndicLiteratureAssistant/1.0 (https://github.com/saluja-ji/indicwiki; contact: educational-research@example.com)",
		rateLimiter:   time.Tick(60 * time.Millisecond), // Cap outbound requests at ~16 req/sec to stay safely within Wikimedia's guidelines
		categoryCache: make(map[string]cachedCategory),
		authorCache:   make(map[string]cachedAuthor),
	}
}

// NormalizeCategory turns user inputs or full Wikimedia category links into clean, canonical MediaWiki category titles.
func NormalizeCategory(input string) string {
	input = strings.TrimSpace(input)
	if strings.Contains(input, "commons.wikimedia.org/wiki/") {
		parts := strings.Split(input, "commons.wikimedia.org/wiki/")
		if len(parts) > 1 {
			decoded, err := url.QueryUnescape(parts[1])
			if err == nil {
				input = decoded
			} else {
				input = parts[1]
			}
		}
	}
	input = strings.TrimSpace(input)

	// Helpful alias mappings so users can search simple terms like 'Sanskrit texts' or 'Bengali' and land on the right category
	lower := strings.ToLower(input)
	switch {
	case strings.Contains(lower, "sanskrit manuscripts") || strings.Contains(lower, "sanskrit texts") || strings.Contains(lower, "sanskrit"):
		return "Category:Sanskrit-language books"
	case strings.Contains(lower, "hindi"):
		return "Category:Hindi-language books"
	case strings.Contains(lower, "bengali"):
		return "Category:Bengali scanned books by writer"
	case strings.Contains(lower, "marathi"):
		return "Category:Marathi-language_books"
	}

	if !strings.HasPrefix(strings.ToLower(input), "category:") {
		input = "Category:" + input
	}
	return input
}

// IsCategoryQuery checks if a given search string refers to a Wikimedia Category rather than a single author.
func IsCategoryQuery(input string) bool {
	lower := strings.ToLower(strings.TrimSpace(input))
	return strings.HasPrefix(lower, "category:") ||
		strings.Contains(lower, "commons.wikimedia.org/wiki/category:") ||
		strings.HasSuffix(lower, "-language_books") ||
		strings.HasSuffix(lower, "-language books") ||
		strings.HasSuffix(lower, " books by writer") ||
		strings.Contains(lower, "sanskrit manuscripts") ||
		strings.Contains(lower, "sanskrit texts")
}

// doRequest wraps HTTP GET calls with our custom User-Agent and rate limiter compliance.
func (c *Client) doRequest(ctx context.Context, apiURL string) (*http.Response, error) {
	// Wait our turn in the rate limiter channel before hitting external servers
	select {
	case <-c.rateLimiter:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Api-User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// SearchAuthor looks up an author across Wikisource and Wikimedia Commons, building a catalog of their available public domain works.
func (c *Client) SearchAuthor(ctx context.Context, authorQuery string) (*config.Author, error) {
	authorQuery = strings.TrimSpace(authorQuery)
	if authorQuery == "" {
		return nil, fmt.Errorf("author name cannot be empty")
	}

	cacheKey := strings.ToLower(authorQuery)
	c.cacheMu.RLock()
	if cached, ok := c.authorCache[cacheKey]; ok && time.Now().Before(cached.expiry) {
		c.cacheMu.RUnlock()
		return cached.author, nil
	}
	c.cacheMu.RUnlock()

	canonicalName := authorQuery
	booksMap := make(map[string]string) // title -> URL

	// 1. Try fetching the author's page directly from Wikisource
	wsAuthor, wsBooks, err := c.fetchWikisourceAuthor(ctx, authorQuery)
	if err == nil && len(wsBooks) > 0 {
		if wsAuthor != "" {
			canonicalName = wsAuthor
		}
		for _, b := range wsBooks {
			cleanTitle := cleanBookTitle(b.Title, canonicalName)
			if isValidBookTitle(cleanTitle, canonicalName) {
				booksMap[cleanTitle] = b.URL
			}
		}
	}

	// 2. Query Wikimedia Commons for book categories and scanned files
	commonsAuthor, commonsBooks, err := c.fetchCommonsAuthor(ctx, authorQuery)
	if err == nil {
		if canonicalName == authorQuery && commonsAuthor != "" {
			canonicalName = commonsAuthor
		}
		for _, b := range commonsBooks {
			cleanTitle := cleanBookTitle(b.Title, canonicalName)
			if isValidBookTitle(cleanTitle, canonicalName) {
				if _, exists := booksMap[cleanTitle]; !exists {
					booksMap[cleanTitle] = b.URL
				}
			}
		}
	}

	// 3. Fallback to searching main namespace texts on Wikisource
	if len(booksMap) == 0 {
		fallbackBooks, err := c.searchWikisourceTexts(ctx, authorQuery)
		if err == nil {
			for _, b := range fallbackBooks {
				cleanTitle := cleanBookTitle(b.Title, canonicalName)
				if isValidBookTitle(cleanTitle, canonicalName) {
					booksMap[cleanTitle] = b.URL
				}
			}
		}
	}

	if len(booksMap) == 0 {
		// Retry once without honorifics, e.g. "Sant Tukaram" -> "Tukaram"
		if stripped := stripHonorific(authorQuery); stripped != authorQuery {
			return c.SearchAuthor(ctx, stripped)
		}
		return nil, fmt.Errorf("no literary works found on Wikimedia Commons or Wikisource for '%s'", authorQuery)
	}

	var books []config.Book
	for title, urlStr := range booksMap {
		books = append(books, config.Book{
			Title:      title,
			CommonsURL: urlStr,
		})
		if len(books) >= 15 {
			break
		}
	}

	result := &config.Author{
		Name:  canonicalName,
		Books: books,
	}

	// Cache discovered author for 2 hours to keep future queries snappy
	c.cacheMu.Lock()
	c.authorCache[cacheKey] = cachedAuthor{
		author: result,
		expiry: time.Now().Add(2 * time.Hour),
	}
	c.cacheMu.Unlock()

	return result, nil
}

// BrowseCategory crawls a Wikimedia category to discover authors and digitized manuscripts, utilizing worker pools for fast, parallel queries.
func (c *Client) BrowseCategory(ctx context.Context, categoryInput string) ([]config.Author, error) {
	catTitle := NormalizeCategory(categoryInput)
	cacheKey := strings.ToLower(catTitle)

	// Check if we already crawled this category recently
	c.cacheMu.RLock()
	if cached, ok := c.categoryCache[cacheKey]; ok && time.Now().Before(cached.expiry) {
		c.cacheMu.RUnlock()
		return cached.authors, nil
	}
	c.cacheMu.RUnlock()

	// Query category members (both subcategories and direct files)
	apiURL := fmt.Sprintf(
		"https://commons.wikimedia.org/w/api.php?action=query&list=categorymembers&cmtitle=%s&cmtype=subcat|file&cmlimit=60&format=json",
		url.QueryEscape(catTitle),
	)

	resp, err := c.doRequest(ctx, apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to query Wikimedia category '%s': %w", catTitle, err)
	}
	defer resp.Body.Close()

	var data struct {
		Query struct {
			CategoryMembers []struct {
				Title string `json:"title"`
				NS    int    `json:"ns"`
			} `json:"categorymembers"`
		} `json:"query"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to parse category data: %w", err)
	}

	type subcatTask struct {
		subcatTitle string
		authorName  string
	}

	var tasks []subcatTask
	directFilesMap := make(map[string][]config.Book) // AuthorName -> Books

	for _, member := range data.Query.CategoryMembers {
		if member.NS == 14 { // Subcategory
			subcat := member.Title
			if isExcludedCategory(subcat) {
				continue
			}

			authorName := extractAuthorFromCategory(subcat)
			if authorName == "" {
				// For categories like Category:Sanskrit-language writers or collections,
				// the subcategory name directly represents an author (e.g. Category:Ashvaghosha)
				authorName = cleanAuthorNameFromCat(subcat)
			}

			if authorName != "" && !isExcludedAuthorName(authorName) {
				tasks = append(tasks, subcatTask{
					subcatTitle: subcat,
					authorName:  authorName,
				})
			}
		} else if member.NS == 6 { // Direct File in Category
			fileName := member.Title
			lowerFile := strings.ToLower(fileName)
			if strings.HasSuffix(lowerFile, ".pdf") || strings.HasSuffix(lowerFile, ".djvu") || strings.HasSuffix(lowerFile, ".epub") {
				author, bookTitle := extractAuthorAndTitleFromFile(fileName)
				if author != "" && bookTitle != "" {
					pageURL := fmt.Sprintf("https://commons.wikimedia.org/wiki/%s", url.PathEscape(strings.ReplaceAll(fileName, " ", "_")))
					directFilesMap[author] = append(directFilesMap[author], config.Book{
						Title:      bookTitle,
						CommonsURL: pageURL,
					})
				}
			}
		}
	}

	// Limit to max 15 subcategories to ensure fast response under 5 seconds
	if len(tasks) > 15 {
		tasks = tasks[:15]
	}

	// Parallel worker pool (max 4 workers) to fetch books for subcategories smoothly
	type authorResult struct {
		author config.Author
		ok     bool
	}

	resultChan := make(chan authorResult, len(tasks))
	taskChan := make(chan subcatTask, len(tasks))

	for _, t := range tasks {
		taskChan <- t
	}
	close(taskChan)

	numWorkers := 4
	if len(tasks) < numWorkers {
		numWorkers = len(tasks)
	}

	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range taskChan {
				// Per-item timeout of 3.5 seconds so a slow subcategory never blocks the whole request
				subCtx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
				books, err := c.fetchBooksFromCategory(subCtx, task.subcatTitle, task.authorName)
				cancel()

				if err == nil && len(books) > 0 {
					var configBooks []config.Book
					for _, b := range books {
						configBooks = append(configBooks, config.Book{
							Title:      b.Title,
							CommonsURL: b.URL,
						})
						if len(configBooks) >= 15 {
							break
						}
					}
					resultChan <- authorResult{
						author: config.Author{
							Name:  task.authorName,
							Books: configBooks,
						},
						ok: true,
					}
				} else {
					resultChan <- authorResult{ok: false}
				}
			}
		}()
	}

	wg.Wait()
	close(resultChan)

	var authors []config.Author
	authorSeen := make(map[string]bool)

	for r := range resultChan {
		if r.ok && len(r.author.Books) > 0 {
			lowerName := strings.ToLower(r.author.Name)
			if !authorSeen[lowerName] {
				authorSeen[lowerName] = true
				authors = append(authors, r.author)
			}
		}
	}

	// Add authors discovered from direct category files
	for authName, bks := range directFilesMap {
		lowerName := strings.ToLower(authName)
		if !authorSeen[lowerName] && len(bks) > 0 {
			authorSeen[lowerName] = true
			authors = append(authors, config.Author{
				Name:  authName,
				Books: bks,
			})
		}
	}

	// If subcategories were dry, fallback to searching for language writers on Sanskrit/Hindi
	if len(authors) == 0 && (strings.Contains(catTitle, "Sanskrit") || strings.Contains(catTitle, "Hindi")) {
		fallbackCat := "Category:Sanskrit-language writers"
		if strings.Contains(catTitle, "Hindi") {
			fallbackCat = "Category:Hindi-language writers"
		}
		if catTitle != fallbackCat {
			return c.BrowseCategory(ctx, fallbackCat)
		}
	}

	if len(authors) == 0 {
		return nil, fmt.Errorf("no authors with digitized works found in '%s'", catTitle)
	}

	// Save in cache for 1 hour
	c.cacheMu.Lock()
	c.categoryCache[cacheKey] = cachedCategory{
		authors: authors,
		expiry:  time.Now().Add(1 * time.Hour),
	}
	c.cacheMu.Unlock()

	log.Printf("Successfully browsed '%s': discovered %d authors", catTitle, len(authors))
	return authors, nil
}

type bookItem struct {
	Title string
	URL   string
}

// fetchWikisourceAuthor tries to find and parse Author:<Name> on Wikisource.
func (c *Client) fetchWikisourceAuthor(ctx context.Context, authorName string) (string, []bookItem, error) {
	pageTitle := "Author:" + strings.ReplaceAll(authorName, " ", "_")
	books, err := c.parseWikisourcePage(ctx, pageTitle)
	if err == nil && len(books) > 0 {
		return authorName, books, nil
	}

	apiURL := fmt.Sprintf(
		"https://en.wikisource.org/w/api.php?action=query&list=search&srsearch=%s&srnamespace=102&format=json",
		url.QueryEscape("Author:"+authorName),
	)

	resp, err := c.doRequest(ctx, apiURL)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	var searchResp struct {
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return "", nil, err
	}

	if len(searchResp.Query.Search) == 0 {
		return "", nil, fmt.Errorf("no author page found on Wikisource")
	}

	matchedTitle := searchResp.Query.Search[0].Title
	cleanName := strings.TrimPrefix(matchedTitle, "Author:")

	parsedBooks, err := c.parseWikisourcePage(ctx, matchedTitle)
	if err != nil {
		return cleanName, nil, err
	}

	return cleanName, parsedBooks, nil
}

func (c *Client) parseWikisourcePage(ctx context.Context, pageTitle string) ([]bookItem, error) {
	apiURL := fmt.Sprintf(
		"https://en.wikisource.org/w/api.php?action=parse&page=%s&prop=links&format=json",
		url.QueryEscape(pageTitle),
	)

	resp, err := c.doRequest(ctx, apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var parseResp struct {
		Parse struct {
			Title string `json:"title"`
			Links []struct {
				NS    int    `json:"ns"`
				Title string `json:"*"`
			} `json:"links"`
		} `json:"parse"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&parseResp); err != nil {
		return nil, err
	}

	var results []bookItem
	for _, link := range parseResp.Parse.Links {
		if link.NS == 0 || link.NS == 106 {
			title := link.Title
			if strings.HasPrefix(title, "Portal:") || strings.HasPrefix(title, "Help:") ||
				strings.HasPrefix(title, "Wikisource:") || strings.HasPrefix(title, "File:") ||
				strings.HasPrefix(title, "Category:") || strings.HasPrefix(title, "Creator:") {
				continue
			}
			linkURL := fmt.Sprintf("https://en.wikisource.org/wiki/%s", url.PathEscape(strings.ReplaceAll(title, " ", "_")))
			results = append(results, bookItem{
				Title: title,
				URL:   linkURL,
			})
		}
	}

	return results, nil
}

// fetchCommonsAuthor searches Wikimedia Commons for categories related to an author.
func (c *Client) fetchCommonsAuthor(ctx context.Context, authorName string) (string, []bookItem, error) {
	targetCategories := []string{
		fmt.Sprintf("Category:Books by %s", authorName),
		fmt.Sprintf("Category:Book by %s", authorName),
		fmt.Sprintf("Category:Bengali scanned books by %s", authorName),
		fmt.Sprintf("Category:%s", authorName),
	}

	var allBooks []bookItem
	var canonicalAuthor = authorName

	for _, catName := range targetCategories {
		books, err := c.fetchBooksFromCategory(ctx, catName, authorName)
		if err == nil && len(books) > 0 {
			allBooks = append(allBooks, books...)
		}
	}

	if len(allBooks) > 0 {
		return canonicalAuthor, allBooks, nil
	}

	apiURL := fmt.Sprintf(
		"https://commons.wikimedia.org/w/api.php?action=query&list=search&srsearch=%s&srnamespace=14&format=json",
		url.QueryEscape(authorName),
	)

	resp, err := c.doRequest(ctx, apiURL)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	var searchResp struct {
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return "", nil, err
	}

	if len(searchResp.Query.Search) == 0 {
		return "", nil, fmt.Errorf("no commons category found")
	}

	mainCategory := searchResp.Query.Search[0].Title
	cleanAuthor := strings.TrimPrefix(mainCategory, "Category:")

	books, err := c.fetchBooksFromCategory(ctx, mainCategory, cleanAuthor)
	if err == nil && len(books) > 0 {
		return cleanAuthor, books, nil
	}

	return cleanAuthor, nil, fmt.Errorf("no books found under category")
}

// fetchBooksFromCategory fetches both subcategories and direct files (.pdf, .djvu) in a category.
func (c *Client) fetchBooksFromCategory(ctx context.Context, categoryTitle, authorName string) ([]bookItem, error) {
	cmURL := fmt.Sprintf(
		"https://commons.wikimedia.org/w/api.php?action=query&list=categorymembers&cmtitle=%s&cmtype=page|subcat|file&cmlimit=35&format=json",
		url.QueryEscape(categoryTitle),
	)

	resp, err := c.doRequest(ctx, cmURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var cmData struct {
		Query struct {
			CategoryMembers []struct {
				Title string `json:"title"`
				NS    int    `json:"ns"`
			} `json:"categorymembers"`
		} `json:"query"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&cmData); err != nil {
		return nil, err
	}

	var results []bookItem
	for _, cm := range cmData.Query.CategoryMembers {
		if cm.NS == 14 {
			// Subcategory
			subcatName := strings.TrimPrefix(cm.Title, "Category:")
			if isRelevantWorkCategory(subcatName, authorName) {
				if strings.HasPrefix(strings.ToLower(subcatName), "books by") || strings.HasPrefix(strings.ToLower(subcatName), "book by") {
					nestedBooks, _ := c.fetchBooksFromCategory(ctx, cm.Title, authorName)
					results = append(results, nestedBooks...)
				} else {
					pageURL := fmt.Sprintf("https://commons.wikimedia.org/wiki/%s", url.PathEscape(strings.ReplaceAll(cm.Title, " ", "_")))
					results = append(results, bookItem{
						Title: subcatName,
						URL:   pageURL,
					})
				}
			}
		} else if cm.NS == 6 {
			// File namespace
			fileName := cm.Title
			lowerFile := strings.ToLower(fileName)
			if strings.HasSuffix(lowerFile, ".pdf") || strings.HasSuffix(lowerFile, ".djvu") || strings.HasSuffix(lowerFile, ".epub") {
				cleanTitle := cleanBookTitle(fileName, authorName)
				if isValidBookTitle(cleanTitle, authorName) {
					pageURL := fmt.Sprintf("https://commons.wikimedia.org/wiki/%s", url.PathEscape(strings.ReplaceAll(fileName, " ", "_")))
					results = append(results, bookItem{
						Title: cleanTitle,
						URL:   pageURL,
					})
				}
			}
		}
	}

	return results, nil
}

// searchWikisourceTexts searches for main-namespace texts mentioning author.
func (c *Client) searchWikisourceTexts(ctx context.Context, authorName string) ([]bookItem, error) {
	apiURL := fmt.Sprintf(
		"https://en.wikisource.org/w/api.php?action=query&list=search&srsearch=%s&srnamespace=0&srlimit=10&format=json",
		url.QueryEscape(authorName),
	)

	resp, err := c.doRequest(ctx, apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var searchResp struct {
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	var results []bookItem
	for _, item := range searchResp.Query.Search {
		title := item.Title
		if !strings.Contains(title, ":") {
			linkURL := fmt.Sprintf("https://en.wikisource.org/wiki/%s", url.PathEscape(strings.ReplaceAll(title, " ", "_")))
			results = append(results, bookItem{
				Title: title,
				URL:   linkURL,
			})
		}
	}

	return results, nil
}

var (
	fileExtRegex   = regexp.MustCompile(`(?i)\.(djvu|pdf|epub|jpg|jpeg|png|svg|ogg|mp3|gif|tiff)$`)
	indexPrefixReg = regexp.MustCompile(`^Index:`)
	creatorPrefix  = regexp.MustCompile(`^Creator:`)
	filePrefix     = regexp.MustCompile(`(?i)^File:`)
)

func cleanBookTitle(rawTitle, authorName string) string {
	title := strings.TrimSpace(rawTitle)
	title = indexPrefixReg.ReplaceAllString(title, "")
	title = creatorPrefix.ReplaceAllString(title, "")
	title = filePrefix.ReplaceAllString(title, "")
	title = fileExtRegex.ReplaceAllString(title, "")

	if authorName != "" {
		title = strings.ReplaceAll(title, " - "+authorName, "")
		title = strings.ReplaceAll(title, " by "+authorName, "")
		title = strings.ReplaceAll(title, " ("+authorName+")", "")
	}

	if idx := strings.LastIndex(title, "/"); idx != -1 {
		title = title[idx+1:]
	}

	title = strings.TrimSpace(title)
	return title
}

func isValidBookTitle(title, authorName string) bool {
	if len(title) <= 1 {
		return false
	}
	lower := strings.ToLower(title)
	authorLower := strings.ToLower(authorName)

	if lower == authorLower || lower == "works" || lower == "speeches" || lower == "books" {
		return false
	}

	ignoredPrefixes := []string{"image:", "creator:", "category:", "template:", "help:", "portal:", "draft:", "talk:"}
	for _, p := range ignoredPrefixes {
		if strings.HasPrefix(lower, p) {
			return false
		}
	}

	blacklisted := []string{
		"photograph", "monument", "statue", "tomb", "museum", "street", "stamp",
		"signature", "portrait", "vessel", "session", "lake", "march", "addressing",
		"tree in", "plant", "trial of", "charlie chaplin", "bundesarchiv", "books about",
	}
	for _, b := range blacklisted {
		if strings.Contains(lower, b) {
			return false
		}
	}

	return true
}

func isRelevantWorkCategory(categoryTitle, authorName string) bool {
	lower := strings.ToLower(categoryTitle)
	authorLower := strings.ToLower(authorName)

	if lower == authorLower {
		return false
	}

	blacklistedKeywords := []string{
		"tomb", "statue", "museum", "street", "stamp", "in art", "portrait", "photo",
		"people", "births", "deaths", "burial", "memorial", "grave", "quotes",
		"signature", "plaque", "house", "haveli", "depictions", "audio", "video",
		"institutions", "award", "named after", "films about", "adaptations",
		"vessels", "patrol", "session", "road", "monument", "books about",
	}
	for _, b := range blacklistedKeywords {
		if strings.Contains(lower, b) {
			return false
		}
	}
	return true
}

func extractAuthorFromCategory(catTitle string) string {
	clean := strings.TrimPrefix(catTitle, "Category:")
	clean = strings.TrimSpace(clean)

	prefixes := []string{
		"Books by ",
		"Book by ",
		"Books By ",
		"Bengali scanned books by ",
		"Marathi books by ",
		"Hindi books by ",
		"Sanskrit books by ",
		"Books authored by ",
	}

	for _, p := range prefixes {
		if strings.HasPrefix(clean, p) {
			return strings.TrimSpace(strings.TrimPrefix(clean, p))
		}
	}

	return ""
}

func cleanAuthorNameFromCat(catTitle string) string {
	clean := strings.TrimPrefix(catTitle, "Category:")
	clean = strings.TrimSpace(clean)

	// Strip parenthetical disambiguations like "(poet)" or "(writer)"
	clean = regexp.MustCompile(`\s*\((poet|writer|philosopher|author|scholar)\)`).ReplaceAllString(clean, "")
	clean = strings.TrimSpace(clean)
	return clean
}

func isExcludedAuthorName(name string) bool {
	lower := strings.ToLower(name)
	excluded := []string{
		"sanskrit text", "sanskrit books", "sanskrit manuscripts", "hindi stories",
		"hindi dictionaries", "hindi wikisource", "novels in hindi", "djvu files",
		"recipients of", "grammarians", "manuscripts in", "scanned by", "grant",
		"published by", "libraries", "book covers", "works", "translations",
	}
	for _, ex := range excluded {
		if strings.Contains(lower, ex) {
			return true
		}
	}
	return false
}

func isExcludedCategory(catTitle string) bool {
	lower := strings.ToLower(catTitle)
	excluded := []string{
		"digitized from the grant",
		"published by",
		"scanned by",
		"scanned in",
		"public library",
		"extracted from",
		"dictionaries",
		"bibles",
		"book covers",
	}
	for _, ex := range excluded {
		if strings.Contains(lower, ex) {
			return true
		}
	}
	return false
}

// extractAuthorAndTitleFromFile extracts potential author and title from a book filename
// e.g. "File:Śrīmahābhāratam. Śrīmanmaharṣi Vedavyāsaviracitam. Vol. 1.pdf" -> ("Vedavyasa", "Śrīmahābhāratam Vol. 1")
func extractAuthorAndTitleFromFile(fileName string) (string, string) {
	clean := cleanBookTitle(fileName, "")
	lower := strings.ToLower(clean)

	// Sanskrit classics heuristics
	if strings.Contains(lower, "mahabharata") || strings.Contains(lower, "mahābhāratam") || strings.Contains(lower, "vedavyas") {
		return "Vedavyasa", clean
	}
	if strings.Contains(lower, "bhavartha") || strings.Contains(lower, "bhagavad gita") {
		return "Vedavyasa", clean
	}
	if strings.Contains(lower, "siddhāntaśiromaṇi") || strings.Contains(lower, "bijaganita") {
		return "Bhaskara II", clean
	}
	if strings.Contains(lower, "linganushasana") && strings.Contains(lower, "vamana") {
		return "Vamana", clean
	}
	if strings.Contains(lower, "rasarnavasudhakara") {
		return "Singabhupala", clean
	}
	if strings.Contains(lower, "bhakta mala") && strings.Contains(lower, "nabhadas") {
		return "Nabhadas", clean
	}
	if strings.Contains(lower, "bharatendu harishchandra") {
		return "Bharatendu Harishchandra", clean
	}
	if strings.Contains(lower, "priyapravaas") {
		return "Ayodhya Prasad Upadhyay Harioudh", clean
	}

	return "", ""
}

// stripHonorific removes a leading title such as "Sant" or "Swami" from an author query.
func stripHonorific(name string) string {
	words := strings.Fields(name)
	if len(words) < 2 {
		return name
	}
	switch strings.ToLower(strings.TrimSuffix(words[0], ".")) {
	case "sant", "saint", "shri", "sri", "swami", "pandit", "maharshi", "acharya", "guru", "dr":
		return strings.Join(words[1:], " ")
	}
	return name
}
