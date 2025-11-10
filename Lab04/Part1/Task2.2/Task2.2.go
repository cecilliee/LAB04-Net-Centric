// The package main declaration indicates that this is an executable program.
package main

// We import all the necessary standard library packages.
// - "encoding/json": for converting Go structs to/from JSON.
// - "fmt": for formatted printing to the console.
// - "net/http": to make HTTP requests to the API.
// - "net/url": to safely encode text for use in URLs.
// - "os": to write files to the operating system (for saving JSON).
// - "sort": to sort our final results by rating or genre count.
// - "strings": for text manipulation, like cleaning up titles and summaries.
// - "sync": for safe concurrent operations (using goroutines).
// - "time": for adding timestamps and setting HTTP client timeouts.
import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// --- Universal Data Structure ---

// MovieInfo is our standardized, "perfect" representation of a movie or TV show.
// No matter where the data comes from (API, scraper, etc.), it will be converted
// into this structure. This is a key concept called "Data Normalization".
type MovieInfo struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	// `omitempty` means if the Director field is empty, it won't be included in the JSON output.
	// This is useful since the TVMaze API doesn't provide director info.
	Director    string   `json:"director,omitempty"`
	Year        int      `json:"year"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	Rating      float64  `json:"rating"`
	Duration    int      `json:"duration_minutes,omitempty"`
	// The `Source` field is crucial for knowing where this data originated.
	Source      string   `json:"source"`
	LastUpdated string   `json:"last_updated"`
}

// --- TVMaze Client Code (The "Engine" for one data source) ---
// This section is dedicated to communicating directly with the TVMaze API.
// It knows the specific details of TVMaze's URLs and JSON structure.

const TVMazeBaseURL = "https://api.tvmaze.com"

// TVMazeSearchWrapper is a struct that EXACTLY matches the JSON structure
// returned by the TVMaze search endpoint. Its only job is to accurately
// "catch" the raw data from the API.
type TVMazeSearchWrapper struct {
	Show struct {
		ID        int      `json:"id"`
		Name      string   `json:"name"`
		Summary   string   `json:"summary"`
		Premiered string   `json:"premiered"`
		Genres    []string `json:"genres"`
		Rating    struct {
			Average float64 `json:"average"`
		} `json:"rating"`
	} `json:"show"`
}

// TVmazeClient holds the configuration for our API client.
type TVmazeClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewTVmazeClient is a constructor function that creates and configures a new client.
func NewTVmazeClient() *TVmazeClient {
	return &TVmazeClient{
		BaseURL: TVMazeBaseURL,
		HTTPClient: &http.Client{
			// Always set a timeout on HTTP clients to prevent your program from hanging indefinitely.
			Timeout: 15 * time.Second,
		},
	}
}

// searchShows performs the actual API call to search for shows.
func (c *TVmazeClient) searchShows(query string) ([]TVMazeSearchWrapper, error) {
	// url.QueryEscape makes the query safe to include in a URL.
	// For example, it converts "Law & Order" to "Law+%26+Order".
	safeQuery := url.QueryEscape(query)
	url := fmt.Sprintf("%s/search/shows?q=%s", c.BaseURL, safeQuery)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	// `defer` ensures resp.Body.Close() is called right before the function exits.
	// This is crucial to prevent resource leaks.
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search bad status: %d", resp.StatusCode)
	}

	var searchResults []TVMazeSearchWrapper
	// json.NewDecoder is an efficient way to parse JSON directly from a stream (like an HTTP response body).
	if err := json.NewDecoder(resp.Body).Decode(&searchResults); err != nil {
		return nil, fmt.Errorf("search JSON parse failed: %w", err)
	}
	return searchResults, nil
}

// --- Abstraction Layer (The "Contract") ---

// MovieSource is an interface. An interface defines a "contract" of behavior.
// ANY struct that has the methods `GetMovies` and `GetName` is considered a `MovieSource`.
// This is incredibly powerful because it allows our aggregator to work with ANY data source,
// as long as it respects this contract. We can add more sources without changing the aggregator.
type MovieSource interface {
	GetMovies(query string, limit int) ([]MovieInfo, error)
	GetName() string
}

// --- TVMazeSource Implementation (The "Adapter") ---
// This struct makes our TVmazeClient "fit" the MovieSource interface contract.

type TVMazeSource struct {
	client *TVmazeClient
}

// NewTVMazeSource creates a new source adapter.
func NewTVMazeSource() *TVMazeSource {
	return &TVMazeSource{
		client: NewTVmazeClient(),
	}
}

// GetMovies implements the MovieSource interface. This is the "translation" layer.
func (t *TVMazeSource) GetMovies(query string, limit int) ([]MovieInfo, error) {
	fmt.Printf("Querying %s...\n", t.GetName())
	
	// Step 1: Get the raw, source-specific data using the underlying client.
	rawShows, err := t.client.searchShows(query)
	if err != nil {
		return nil, err
	}
	fmt.Printf("  -> Found %d results from %s\n", len(rawShows), t.GetName())

	// Step 2: Translate the raw data (TVMazeSearchWrapper) into our universal format (MovieInfo).
	var movies []MovieInfo
	for _, raw := range rawShows {
		show := raw.Show
		
		// Clean the summary data, as API data is often not perfectly clean.
		summary := strings.ReplaceAll(show.Summary, "<p>", "")
		summary = strings.ReplaceAll(summary, "</p>", "")
		summary = strings.ReplaceAll(summary, "<b>", "")
		summary = strings.ReplaceAll(summary, "</b>", "")

		// Create the standardized MovieInfo struct.
		info := MovieInfo{
			// We prefix the ID with the source name to prevent ID conflicts
			// between different sources (e.g., TVMaze ID 1 vs. Mock ID 1).
			ID:          fmt.Sprintf("tvmaze-%d", show.ID),
			Title:       show.Name,
			Year:        extractYear(show.Premiered),
			Description: summary,
			Genres:      show.Genres,
			Rating:      show.Rating.Average,
			Source:      t.GetName(), // Set the source name.
			LastUpdated: time.Now().Format(time.RFC3339),
		}
		movies = append(movies, info)
	}
	
	// Step 3: Enforce the limit requested by the caller.
	if len(movies) > limit {
		return movies[:limit], nil
	}
	return movies, nil
}

// GetName also implements the MovieSource interface.
func (t *TVMazeSource) GetName() string {
	return "TVMaze"
}

// --- MockScraperSource Implementation (Another "Adapter") ---
// This simulates a completely different data source to test our aggregator.

type MockScraperSource struct {
	name string
}

func NewMockScraperSource(name string) *MockScraperSource {
	return &MockScraperSource{name: name}
}

// GetMovies for the mock source returns hardcoded data.
func (m *MockScraperSource) GetMovies(query string, limit int) ([]MovieInfo, error) {
	fmt.Printf("Querying %s...\n", m.GetName())
	// Notice this data is already in the MovieInfo format.
	mockMovies := []MovieInfo{
		{ID: "mock-1", Title: strings.Title(query) + ": The Movie", Year: 2021, Genres: []string{"Action", "Comedy"}, Rating: 6.8, Source: m.name},
		{ID: "mock-2", Title: "The Amazing " + strings.Title(query), Year: 2022, Genres: []string{"Adventure"}, Rating: 8.1, Source: m.name},
	}
	fmt.Printf("  -> Found %d results from %s\n", len(mockMovies), m.GetName())
	return mockMovies, nil
}

func (m *MockScraperSource) GetName() string {
	return m.name
}

// --- Aggregator Logic (The "Orchestrator") ---

// MovieAggregator holds a list of sources that follow our "contract".
type MovieAggregator struct {
	Sources []MovieSource
}

func NewMovieAggregator(sources ...MovieSource) *MovieAggregator {
	return &MovieAggregator{Sources: sources}
}

// Search queries all sources concurrently.
func (a *MovieAggregator) Search(query string, limitPerSource int) ([]MovieInfo, error) {
	var allMovies []MovieInfo
	var mu sync.Mutex // A Mutex (mutual exclusion lock) to prevent race conditions.
	var wg sync.WaitGroup // A WaitGroup to wait for all goroutines to finish.

	// Loop over each source and start a new goroutine for it.
	for _, source := range a.Sources {
		wg.Add(1) // Increment the WaitGroup counter.
		// `go func(...)` starts a new concurrent process (a goroutine).
		go func(src MovieSource) {
			// `defer wg.Done()` decrements the counter when the goroutine finishes.
			defer wg.Done()
			
			movies, err := src.GetMovies(query, limitPerSource)
			if err != nil {
				fmt.Printf("Error from %s: %v\n", src.GetName(), err)
				return // If one source fails, we just log it and continue.
			}
			
			// We lock the mutex before modifying the shared `allMovies` slice.
			// This ensures that two goroutines don't try to write to the slice at the exact same time.
			mu.Lock()
			allMovies = append(allMovies, movies...)
			mu.Unlock() // Unlock after we're done.
		}(source)
	}
	
	// `wg.Wait()` blocks here until the WaitGroup counter is zero (i.e., all goroutines have called `Done()`).
	wg.Wait()
	
	fmt.Printf("\nTotal results before deduplication: %d\n", len(allMovies))
	// After all data is collected, we clean it up.
	deduplicated := deduplicateMovies(allMovies)
	return deduplicated, nil
}

// deduplicateMovies finds similar movies and merges their data.
func deduplicateMovies(movies []MovieInfo) []MovieInfo {
	// We use a map to store the unique movies, with a normalized title as the key.
	// This makes lookups very fast.
	mergedMovies := make(map[string]MovieInfo)

	// Loop through every movie we fetched.
	for _, movie := range movies {
		foundMatch := false
		// Check if it's similar to any movie we've already processed.
		for key, existingMovie := range mergedMovies {
			if calculateSimilarity(movie.Title, existingMovie.Title) > 0.85 {
				// If we find a match, we MERGE the data.
				merged := existingMovie
				
				// Logic: Keep the highest rating.
				if movie.Rating > merged.Rating {
					merged.Rating = merged.Rating
				}
				
				// Logic: Combine genres without duplicates.
				// Using a map as a "set" is a common Go idiom for finding unique items.
				genreSet := make(map[string]bool)
				for _, g := range merged.Genres { genreSet[g] = true }
				for _, g := range movie.Genres {
					if !genreSet[g] {
						merged.Genres = append(merged.Genres, g)
					}
				}
				
				// Update the movie in our map with the merged data.
				mergedMovies[key] = merged
				foundMatch = true
				break // Stop looking for other matches for this movie.
			}
		}

		// If we looped through all existing unique movies and found no match,
		// then this movie is new and unique. Add it to our map.
		if !foundMatch {
			key := strings.ToLower(strings.TrimSpace(movie.Title))
			mergedMovies[key] = movie
		}
	}

	// Now, convert the map of unique movies back into a slice.
	var result []MovieInfo
	for _, movie := range mergedMovies {
		result = append(result, movie)
	}
	return result
}


// calculateSimilarity provides a simple score (0.0 to 1.0) of how alike two titles are.
// A real-world application might use a more advanced algorithm like Levenshtein distance.
func calculateSimilarity(title1, title2 string) float64 {
	t1 := strings.ToLower(strings.TrimSpace(title1))
	t2 := strings.ToLower(strings.TrimSpace(title2))
	if t1 == t2 { return 1.0 } // Exact match.
	if strings.Contains(t1, t2) || strings.Contains(t2, t1) { return 0.9 } // One contains the other.
	return 0.0
}

// --- Reporting and Saving ---

// generateReport prints summary statistics about the final, cleaned data.
func generateReport(movies []MovieInfo) {
	fmt.Println("\n=== Movie Aggregation Report ===")
	fmt.Printf("Total unique movies found: %d\n\n", len(movies))

	// Count movies per source.
	sourceCount := make(map[string]int)
	for _, movie := range movies { sourceCount[movie.Source]++ }
	fmt.Println("Movies by Source:")
	for source, count := range sourceCount { fmt.Printf("  - %s: %d movies\n", source, count) }

	// Count movies per genre.
	genreCount := make(map[string]int)
	for _, movie := range movies {
		for _, genre := range movie.Genres { genreCount[genre]++ }
	}
	
	// To find the "Top Genres", we need to sort them by count.
	// We create a temporary struct to hold the genre and its count.
	type genreStat struct { Name  string; Count int }
	var sortedGenres []genreStat
	for name, count := range genreCount { sortedGenres = append(sortedGenres, genreStat{name, count}) }
	// `sort.Slice` allows us to sort based on a custom comparison function.
	sort.Slice(sortedGenres, func(i, j int) bool { return sortedGenres[i].Count > sortedGenres[j].Count })

	fmt.Println("\nTop Genres:")
	for i, gs := range sortedGenres {
		if i >= 5 { break } // Only show the top 5.
		fmt.Printf("  - %s: %d movies\n", gs.Name, gs.Count)
	}
	
	// Calculate the average rating.
	var totalRating float64
	ratedCount := 0
	for _, movie := range movies {
		if movie.Rating > 0 {
			totalRating += movie.Rating
			ratedCount++
		}
	}
	if ratedCount > 0 {
		avgRating := totalRating / float64(ratedCount)
		fmt.Printf("\nAverage Rating: %.2f/10\n", avgRating)
	}
}

// saveToJSON saves the final slice of movies to a nicely formatted JSON file.
func saveToJSON(movies []MovieInfo, filename string) error {
	// `json.MarshalIndent` creates human-readable JSON with indentation.
	data, err := json.MarshalIndent(movies, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal movies to JSON: %w", err)
	}
	
	// `os.WriteFile` writes the byte slice to the specified file.
	err = os.WriteFile(filename, data, 0644) // 0644 is a standard file permission.
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %w", err)
	}

	fmt.Printf("\nSaved %d movies to %s\n", len(movies), filename)
	return nil
}

// --- Helper Functions ---

// extractYear is a small utility function to get the year from a "YYYY-MM-DD" date string.
func extractYear(dateStr string) int {
	if len(dateStr) >= 4 {
		var year int
		// `fmt.Sscanf` can parse formatted strings into variables.
		fmt.Sscanf(dateStr[:4], "%d", &year)
		return year
	}
	return 0
}

// --- Main Execution ---

// The main function is the entry point of the program.
func main() {
	// 1. Set up our aggregator with all the data sources we want to use.
	aggregator := NewMovieAggregator(
		NewTVMazeSource(),
		NewMockScraperSource("MockScraper"),
	)

	// 2. Define the search query.
	query := "the office"
	fmt.Printf("=== Multi-Source Movie Aggregator ===\n")
	fmt.Printf("Searching for: \"%s\"\n\n", query)

	// 3. Run the search, which will query all sources concurrently and aggregate the results.
	movies, err := aggregator.Search(query, 10)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\nFound %d unique movies after deduplication\n", len(movies))

	// 4. Sort the final list by rating (descending) for a nicer presentation.
	sort.Slice(movies, func(i, j int) bool {
		return movies[i].Rating > movies[j].Rating
	})

	// 5. Display the top 3 results.
	for i, movie := range movies {
		if i < 3 {
			fmt.Printf("\n%d. %s (%d)\n", i+1, movie.Title, movie.Year)
			fmt.Printf("   Source: %s\n", movie.Source)
			fmt.Printf("   Rating: %.1f/10\n", movie.Rating)
			fmt.Printf("   Genres: %v\n", movie.Genres)
		}
	}

	// 6. Generate and print the detailed report.
	generateReport(movies)

	// 7. Save the final, clean data to a file.
	saveToJSON(movies, "aggregated_tv_shows.json")
}