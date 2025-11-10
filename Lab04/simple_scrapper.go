package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

// Simple web scraper that fetches a page and extracts all links
func scrapeLinks(url string) ([]string, error) {
	// Step 1: Make HTTP GET request
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}
	
	// Step 2: Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}
	
	// Step 3: Parse HTML
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}
	
	// Step 4: Extract all links
	links := extractLinks(doc)
	return links, nil
}

// Recursive function to walk through HTML tree and find all <a> tags
func extractLinks(n *html.Node) []string {
	var links []string
	
	// Define recursive walker function
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		// If this is an <a> element
		if n.Type == html.ElementNode && n.Data == "a" {
			// Look for href attribute
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					links = append(links, attr.Val)
					break
				}
			}
		}
		
		// Recursively walk through child nodes
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	
	walk(n)
	return links
}

// Extract text content from HTML node
func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data)
	}
	
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += extractText(c)
	}
	return text
}

func main() {
	// Test with a practice website
	url := "http://quotes.toscrape.com/"
	
	fmt.Printf("Scraping links from: %s\n", url)
	links, err := scrapeLinks(url)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("\nFound %d links:\n", len(links))
	for i, link := range links {
		if i < 10 { // Show first 10
			fmt.Printf("  %d. %s\n", i+1, link)
		}
	}
}
