// book_scrapper

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html" //For HTML parsing
)

type Book struct {
	Title string `json:"title"`
	Price string `json:"price"`
	Rating string `json:"rating"`
	Availability string `json:"availability"`
	ImageURL string `json:"image_url"`
}

func saveBooksToJSON(books []Book, filename string) error {
	// Convert books slice to JSON
	jsonData, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal books to JSON: %w", err)
	}

	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %w", err)
	}
	return nil
}

//----------------------------//
// Some utility functions for HTML parsing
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
//----------------------------//



func extractBookData(n *html.Node) Book {
	var book Book

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "img" {
				for _, attr := range n.Attr {
					if attr.Key == "src" {
						book.ImageURL = "http://books.toscrape.com/" + attr.Val
						break
					}
					if attr.Key == "alt" && book.Title == "" {
						book.Title = attr.Val
					}
				}
			}

			if n.Data == "p" || n.Data == "div"{
				for _, attr := range n.Attr {
					if attr.Key == "class" {
						classes := attr.Val

						if strings.Contains(classes, "price_color") {
							book.Price = extractText(n) // Found Price (e.g., "£51.77")
						} else if strings.Contains(classes, "instock availability") {
							book.Availability = extractText(n) // Found Availability (e.g., "In stock")
						} else if strings.Contains(classes, "star-rating") {
							if parts := strings.Split(classes, " "); len(parts) == 2 {
								book.Rating = parts[1] // Found Rating (e.g., "Three")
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


func scrapeBooks(url string) ([]Book, error) {
	// HTTP GET request and error handling
	resp, err := http.Get(url)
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
	var walk func(*html.Node)	//Declare walk function


	walk = func(n *html.Node) {
		//Key logic to find book entries
		if n.Type == html.ElementNode && n.Data == "article" {
			for _, attr := range n.Attr {
				if attr.Key == "class" && strings.Contains(attr.Val, "product_pod") {
					book := extractBookData(n)
					if book.Title != "" {
					books = append(books, book)
					
					}
					return
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}

	walk(doc)
	return books, nil
}

func main() {
	url := "http://books.toscrape.com/catalogue/page-1.html"
	fmt.Printf("Scraping books from:%s")
	books, err := scrapeBooks(url)
	if err != nil {
		fmt.Printf("Error scraping books: %v\n", err)
		return
	}

	fmt.Printf("Found %d books\n", len(books))


	var totalPrice float64
	for _, book := range books {
		var priceStr = strings.TrimLeft(book.Price, "£")
		var price float64
		//Convert string to float
		fmt.Sscanf(priceStr, "%f", &price)
		totalPrice += price
	}

	avgPrice := 0.0
	if len(books) > 0 {
		avgPrice = totalPrice / float64(len(books))
	}

	fmt.Println("Summary:")
	fmt.Println("Total Books:", len(books))
	fmt.Printf("Average Price: £%.2f\n", avgPrice)

	// Save to JSON

	filename := "books.json"
	err = saveBooksToJSON(books, filename)
	if err != nil {
		fmt.Printf("Error saving books to JSON: %v\n", err)
		return
	}
	fmt.Printf("Books data saved to %s\n", filename)
}
