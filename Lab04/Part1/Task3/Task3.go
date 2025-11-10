package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// --- Structs from Task 1.1 and 3.1 ---

// Book represents the data for a single book. (Reused from Task 1.1)
type Book struct {
	Title        string `json:"title"`
	Price        string `json:"price"`
	Rating       string `json:"rating"`
	Availability string `json:"availability"`
	ImageURL     string `json:"image_url"`
}

// ScraperStats holds the statistics for our scraping job.
type ScraperStats struct {
	PagesScraped int
	BooksFound   int
	Errors       int
	StartTime    time.Time
	EndTime      time.Time
}

// --- Web Scraping Logic (Adapted from Task 1.1) ---

// scrapeSinglePage fetches and scrapes all books from a single URL.
// This is your core scraping logic from Task 1.1, now in a reusable function.
func scrapeSinglePage(pageURL string) ([]Book, error) {
	resp, err := http.Get(pageURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var books []Book
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		// Find the book container: <article class="product_pod">
		if n.Type == html.ElementNode && n.Data == "article" {
			for _, attr := range n.Attr {
				if attr.Key == "class" && strings.Contains(attr.Val, "product_pod") {
					book := extractBookData(n)
					if book.Title != "" {
						books = append(books, book)
					}
					// We return here to avoid walking deeper into this book's container
					return
				}
			}
		}
		// Continue walking through the rest of the page
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}

	walk(doc)
	return books, nil
}

// extractBookData extracts information for one book from its HTML container node.
// (Reused directly from Task 1.1)
func extractBookData(n *html.Node) Book {
	var book Book
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "img" {
				for _, attr := range n.Attr {
					if attr.Key == "src" {
						// The image URL needs to be made absolute
						book.ImageURL = "http://books.toscrape.com/" + strings.TrimPrefix(attr.Val, "../")
					}
					if attr.Key == "alt" {
						book.Title = attr.Val
					}
				}
			}
			if n.Data == "p" {
				for _, attr := range n.Attr {
					if attr.Key == "class" {
						classes := attr.Val
						if strings.Contains(classes, "price_color") {
							book.Price = extractText(n)
						} else if strings.Contains(classes, "instock availability") {
							book.Availability = strings.TrimSpace(extractText(n))
						} else if strings.Contains(classes, "star-rating") {
							if parts := strings.Split(classes, " "); len(parts) == 2 {
								book.Rating = parts[1]
							}
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return book
}

// extractText is a helper to get all text from within a node.
// (Reused directly from Task 1.1)
func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += extractText(c)
	}
	return text
}

// --- Pagination Logic (The New Part for Task 3.1) ---

// scrapePaginatedBooks is the main orchestrator for this task.
func scrapePaginatedBooks(baseURL string, maxPages int) ([]Book, *ScraperStats, error) {
	stats := &ScraperStats{
		StartTime: time.Now(),
	}

	var allBooks []Book
	currentURL := baseURL

	for page := 1; page <= maxPages; page++ {
		// TODO: Print progress
		fmt.Printf("Scraping page %d/%d (%s)... ", page, maxPages, currentURL)

		// TODO: Scrape current page
		books, err := scrapeSinglePage(currentURL)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			stats.Errors++
			// Decide whether to continue or stop on error. Here we choose to continue.
			// TODO: Add rate limiting (time.Sleep)
			time.Sleep(1 * time.Second)
			continue // Skip to the next iteration
		}
		
		fmt.Printf("Found %d books\n", len(books))
		allBooks = append(allBooks, books...)

		// TODO: Update statistics
		stats.PagesScraped++
		stats.BooksFound += len(books)
		
		// To find the next page, we need to parse the HTML again.
		// A more optimized version might pass the `doc` object around.
		resp, _ := http.Get(currentURL)
		doc, _ := html.Parse(resp.Body)
		resp.Body.Close()

		// TODO: Find next page URL
		nextPageRelativeURL, hasNextPage := getNextPageURL(doc)
		
		// If no next page, break the loop.
		if !hasNextPage {
			fmt.Println("No more pages to scrape. Finishing.")
			break
		}
		
		// Construct the absolute URL for the next page.
		// We resolve the relative link (e.g., "page-2.html") against the current URL.
		currentURLParsed, _ := url.Parse(currentURL)
		nextPageURLParsed, _ := url.Parse(nextPageRelativeURL)
		currentURL = currentURLParsed.ResolveReference(nextPageURLParsed).String()

		// Rate limit: Be a good internet citizen and don't hammer the server.
		time.Sleep(1 * time.Second)
	}

	stats.EndTime = time.Now()
	return allBooks, stats, nil
}

// getNextPageURL finds the "next" button on the page and returns its link.
func getNextPageURL(doc *html.Node) (string, bool) {
	var nextURL string
	var found = false

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		// If we've already found the link, we can stop searching.
		if found {
			return
		}
		// We are looking for an <li class="next"> element.
		if n.Type == html.ElementNode && n.Data == "li" {
			for _, attr := range n.Attr {
				if attr.Key == "class" && attr.Val == "next" {
					// Once we find the <li>, we need to find the <a> tag inside it.
					var findLink func(*html.Node)
					findLink = func(node *html.Node) {
						if node.Type == html.ElementNode && node.Data == "a" {
							for _, aAttr := range node.Attr {
								if aAttr.Key == "href" {
									nextURL = aAttr.Val
									found = true
									return
								}
							}
						}
						for c := node.FirstChild; c != nil; c = c.NextSibling {
							findLink(c)
						}
					}
					findLink(n) // Start the search for the link inside the <li>
					return
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return nextURL, found
}

// --- Main Execution and Reporting ---

func printStats(stats *ScraperStats) {
	fmt.Println("\n=== Scraping Statistics ===")
	duration := stats.EndTime.Sub(stats.StartTime)
	fmt.Printf("Pages scraped: %d\n", stats.PagesScraped)
	fmt.Printf("Total books found: %d\n", stats.BooksFound)
	fmt.Printf("Errors: %d\n", stats.Errors)
	fmt.Printf("Duration: %.2f seconds\n", duration.Seconds())
	
	if stats.PagesScraped > 0 {
		avg := float64(stats.BooksFound) / float64(stats.PagesScraped)
		fmt.Printf("Average books per page: %.1f\n", avg)
	}
}

func saveBooksToJSON(books []Book, filename string) error {
	jsonData, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		return err
	}
	fmt.Printf("\nSaved %d books to %s\n", len(books), filename)
	return nil
}

func main() {
	// Start at the first page of the catalogue.
	baseURL := "http://books.toscrape.com/catalogue/page-1.html"
	maxPages := 5

	fmt.Printf("Starting paginated scraper...\n")
	fmt.Printf("Base URL: %s\n", baseURL)
	fmt.Printf("Max pages to scrape: %d\n\n", maxPages)

	// Scrape multiple pages.
	allBooks, stats, err := scrapePaginatedBooks(baseURL, maxPages)
	if err != nil {
		fmt.Printf("An error occurred during scraping: %v\n", err)
	}

	// Print statistics.
	printStats(stats)

	// Save all books to JSON.
	if len(allBooks) > 0 {
		saveBooksToJSON(allBooks, "paginated_books.json")
	}
}