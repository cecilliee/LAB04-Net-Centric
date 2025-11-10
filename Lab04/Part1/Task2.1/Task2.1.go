package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	// os and io removed as they are no longer in the final set of implemented functions.
)

const TVMazeBaseURL = "https://api.tvmaze.com"
const PlaceholderKey = "UNUSED" // API key is not needed for TVMaze Search

// --- 1. Data Structures ---

// Renaming the TMDBSearchResponse struct to reflect TVmaze's nested structure
// A search returns an array of these 'wrapper' objects.
type TVMazeSearchWrapper struct {
	Score float64 `json:"score"`
	Show  struct { // TVmaze wraps the show data in a "show" field
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Summary  string `json:"summary"`
		Premiered string `json:"premiered"` 
		Type     string `json:"type"` 
		Rating   struct {
			Average float64 `json:"average"` // Nested Rating
		} `json:"rating"`
		Image struct {
			Medium string `json:"medium"` // Poster URL
		} `json:"image"`
	} `json:"show"`
}

// Renaming Movie struct to Show and updating fields for TVmaze data
type Show struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Premiered   string `json:"premiered"`
	Rating      float64 `json:"rating"`
	ShowType    string `json:"show_type"`
	PosterURL   string `json:"poster_url"`
}

// Client renamed, keeping the struct fields for simplicity, though APIKey/GenreMap are unused.
type TVmazeClient struct {
	APIKey     string // UNUSED by TVmaze Search, but kept for structural compliance
	BaseURL    string
	HTTPClient *http.Client
	GenreMap   map[int]string // UNUSED by TVmaze Search, but kept for structural compliance
}

// --- 2. Client Initialization ---

func NewTVmazeClient(apiKey string) *TVmazeClient {
	// APIKey parameter is received but stored as "unused" for TVmaze.
	return &TVmazeClient{
		APIKey:  apiKey,
		BaseURL: TVMazeBaseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		// Initialize the map, though it won't be filled for this endpoint.
		GenreMap: make(map[int]string), 
	}
}

// --- 3. Adaptation: Genre/Initialization Logic (Kept but simplified/unneeded) ---

// loadGenres is now UNUSED because TVmaze Search doesn't require a genre map
func (c *TVmazeClient) loadGenres() error {
	// Placeholder: This function is required by the original structure but has no 
    // meaningful implementation for the TVmaze search endpoint.
    // It always succeeds and sets the map to an empty one.
	c.GenreMap = make(map[int]string)
	fmt.Println("No genre list needed for TVmaze Search (Simulated 'loadGenres' complete).")
	return nil
}

// --- 4. Adaptation: Detail Lookup Logic (not needed/simplified) ---

// --- 5. Core Search Logic ---

func (c *TVmazeClient) searchShows(query string) ([]Show, error) {
	// 1. Build URL with query parameter. NO API KEY NEEDED.
	safeQuery := url.QueryEscape(query) // Ensures "The Office" -> "The+Office"
	
	// Endpoint: /search/shows?q={query}
	url := fmt.Sprintf("%s/search/shows?q=%s", c.BaseURL, safeQuery)

	// 2. Make HTTP GET request
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search bad status: %d", resp.StatusCode)
	}
    
	// 3. Parse JSON response: Array of TVMazeSearchWrapper objects
	var searchResults []TVMazeSearchWrapper
	if err := json.NewDecoder(resp.Body).Decode(&searchResults); err != nil {
		return nil, fmt.Errorf("search JSON parse failed: %w", err)
	}
    
	// 4. Convert results to the simplified Show struct
	shows := make([]Show, 0, len(searchResults))

	for _, wrapper := range searchResults {
		show := wrapper.Show // Access the nested 'show' object
		
		posterURL := ""
		if show.Image.Medium != "" {
			posterURL = show.Image.Medium // TVmaze provides the direct URL
		}
		
		shows = append(shows, Show{
			ID:          show.ID,
			Title:       show.Name,
			Summary:     show.Summary,
			Premiered:   show.Premiered, 
			Rating:      show.Rating.Average,
            ShowType:    show.Type,
			PosterURL:   posterURL,
		})
	}

	return shows, nil
}

// --- 6. JSON Saving Logic (Renaming Movie -> Show) ---

func saveShowsToJSON(shows []Show, filename string) error {
	jsonData, err := json.MarshalIndent(shows, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %w", err)
	}

	// NOTE: os must be imported if io is used
	// Assuming `os` is imported in the main block.
    // If os is not in the imports, please add: "os"
	// --- Implementation requires io.Writer, using os.WriteFile directly ---
	err = os.WriteFile(filename, jsonData, 0644) 
	if err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}

	return nil
}


// --- 7. Main Execution (Renamed variables and calls) ---

func main() {
	// API key parameter must be provided to fit the NewTMDBClient function signature
	apiKey := PlaceholderKey // UNUSED by TVmaze, but passes the struct initializer
	
	// Use the renamed client function
	client := NewTVmazeClient(apiKey)
	
	// Load genres first (now just a placeholder/initializer)
	client.loadGenres() // No need to check for errors since it does nothing
	
	// Search for shows
	query := "The Office"
	fmt.Printf("Searching for: %s on TVmaze\n", query)
	
	// Renaming the search call and target slice (Movie -> Show)
	shows, err := client.searchShows(query) 
	if err != nil {
		fmt.Printf("Error searching shows: %v\n", err)
		return
	}

    fmt.Printf("Found %d results\n\n", len(shows))
    
    // Display results
    // ... (code to display the top shows, adapted from the original main) ...

    // Display first 2 results
	for i, show := range shows {
        if i >= 2 {
            break
        }
        
        fmt.Printf("Show %d:\n", i+1)
        fmt.Printf("  ID: %d\n", show.ID)
        fmt.Printf("  Title: %s\n", show.Title)
        fmt.Printf("  Premiered: %s\n", show.Premiered)
        fmt.Printf("  Type: %s\n", show.ShowType)
        fmt.Printf("  Rating: %.2f/10\n", show.Rating)
        
        // Basic check/truncation for the summary
        summary := show.Summary 
        if len(summary) > 75 {
            summary = summary[:75] + "..."
        }
        
        // Remove HTML tags from the summary if present (common issue with TVmaze)
        summary = strings.ReplaceAll(summary, "<p>", "")
        summary = strings.ReplaceAll(summary, "</p>", "")
        
        fmt.Printf("  Summary: %s\n\n", summary) 
    }
	
	// Save to JSON
	filename := "tvmaze_results.json"
	err = saveShowsToJSON(shows, filename) // Renamed call
	if err != nil {
		fmt.Printf("Error saving to JSON: %v\n", err)
		return
	}
	
	fmt.Printf("Saved %d shows to %s\n", len(shows), filename)
}