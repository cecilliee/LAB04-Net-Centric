package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// --- Prerequisite Structs (Refactored for TVMaze) ---

// ShowInfo is our unified, normalized data structure.
// Renamed from MovieInfo to be more accurate for the TVMaze API.
type ShowInfo struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Year        int      `json:"year"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	Rating      float64  `json:"rating"`
	Source      string   `json:"source"`
	LastUpdated string   `json:"last_updated"`
}

// TVmazeClient and its related structs for API interaction.
type TVmazeClient struct {
	BaseURL    string
	HTTPClient *http.Client
}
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

// --- Database Structure and Interface ---

// ShowDatabase is our in-memory database for TV shows.
type ShowDatabase struct {
	Shows       map[string]ShowInfo `json:"shows"`
	Genres      map[string][]string `json:"genres"`
	Years       map[int][]string    `json:"years"`
	LastUpdated time.Time           `json:"last_updated"`
	TotalCount  int                 `json:"total_count"`
}

// ShowDB defines the complete interface for all database operations.
type ShowDB interface {
	Add(show ShowInfo) error
	Get(id string) (*ShowInfo, error)
	Update(show ShowInfo) error
	Delete(id string) error
	Search(query string) ([]ShowInfo, error)
	GetByGenre(genre string) ([]ShowInfo, error)
	GetByYear(year int) ([]ShowInfo, error)
	Save(filename string) error
	Load(filename string) error
	PrintStatistics()
}

// Compile-time check to ensure *ShowDatabase implements the ShowDB interface.
var _ ShowDB = (*ShowDatabase)(nil)

// --- Constructor and Helpers ---

func NewShowDatabase() *ShowDatabase {
	return &ShowDatabase{
		Shows:  make(map[string]ShowInfo),
		Genres: make(map[string][]string),
		Years:  make(map[int][]string),
	}
}
func removeFromStringSlice(slice []string, itemToRemove string) []string {
	for i, item := range slice { if item == itemToRemove { slice[i] = slice[len(slice)-1]; return slice[:len(slice)-1] } }; return slice
}
func appendIfMissing(slice []string, i string) []string {
	for _, ele := range slice { if ele == i { return slice } }; return append(slice, i)
}

// --- Full CRUD Method Implementations ---

func (db *ShowDatabase) Add(show ShowInfo) error {
	if _, exists := db.Shows[show.ID]; exists { return fmt.Errorf("show ID %s already exists", show.ID) }
	db.Shows[show.ID] = show
	for _, genre := range show.Genres { db.Genres[genre] = appendIfMissing(db.Genres[genre], show.ID) }
	if show.Year > 0 { db.Years[show.Year] = appendIfMissing(db.Years[show.Year], show.ID) }
	db.TotalCount = len(db.Shows)
	return nil
}

func (db *ShowDatabase) Get(id string) (*ShowInfo, error) {
	show, exists := db.Shows[id]; if !exists { return nil, fmt.Errorf("show not found: %s", id) }; return &show, nil
}

func (db *ShowDatabase) Update(show ShowInfo) error {
	oldShow, err := db.Get(show.ID); if err != nil { return err }
	for _, genre := range oldShow.Genres { db.Genres[genre] = removeFromStringSlice(db.Genres[genre], oldShow.ID) }
	if oldShow.Year > 0 { db.Years[oldShow.Year] = removeFromStringSlice(db.Years[oldShow.Year], oldShow.ID) }
	db.Shows[show.ID] = show
	for _, genre := range show.Genres { db.Genres[genre] = appendIfMissing(db.Genres[genre], show.ID) }
	if show.Year > 0 { db.Years[show.Year] = appendIfMissing(db.Years[show.Year], show.ID) }
	return nil
}

func (db *ShowDatabase) Delete(id string) error {
	showToDelete, err := db.Get(id); if err != nil { return err }
	for _, genre := range showToDelete.Genres { db.Genres[genre] = removeFromStringSlice(db.Genres[genre], id); if len(db.Genres[genre]) == 0 { delete(db.Genres, genre) } }
	if showToDelete.Year > 0 { db.Years[showToDelete.Year] = removeFromStringSlice(db.Years[showToDelete.Year], id); if len(db.Years[showToDelete.Year]) == 0 { delete(db.Years, showToDelete.Year) } }
	delete(db.Shows, id)
	db.TotalCount = len(db.Shows)
	return nil
}

func (db *ShowDatabase) Search(query string) ([]ShowInfo, error) {
	var results []ShowInfo; lowerQuery := strings.ToLower(query)
	for _, show := range db.Shows { if strings.Contains(strings.ToLower(show.Title), lowerQuery) { results = append(results, show) } }
	return results, nil
}
func (db *ShowDatabase) GetByGenre(genre string) ([]ShowInfo, error) {
	var results []ShowInfo; showIDs, exists := db.Genres[genre]; if !exists { return results, nil }
	for _, id := range showIDs { if show, err := db.Get(id); err == nil { results = append(results, *show) } }
	return results, nil
}
func (db *ShowDatabase) GetByYear(year int) ([]ShowInfo, error) {
	var results []ShowInfo; showIDs, exists := db.Years[year]; if !exists { return results, nil }
	for _, id := range showIDs { if show, err := db.Get(id); err == nil { results = append(results, *show) } }
	return results, nil
}
func (db *ShowDatabase) Save(filename string) error {
	data, err := json.MarshalIndent(db, "", "  "); if err != nil { return err }; return os.WriteFile(filename, data, 0644)
}
func (db *ShowDatabase) Load(filename string) error {
	data, err := os.ReadFile(filename); if err != nil { return err }; return json.Unmarshal(data, db)
}

// --- Statistics and Reporting ---

func (db *ShowDatabase) PrintStatistics() {
	fmt.Println("\n=== TV Show Database Statistics ===")
	fmt.Printf("Total Shows:     %d\n", db.TotalCount)
	fmt.Printf("Indexed Genres:  %d\n", len(db.Genres))
	fmt.Printf("Indexed Years:   %d\n\n", len(db.Years))

	// Shows per Genre (Top 5)
	fmt.Println("Shows per Genre (Top 5):")
	type stat struct{ Name string; Count int }
	var sortedGenres []stat
	for genre, showIDs := range db.Genres { sortedGenres = append(sortedGenres, stat{genre, len(showIDs)}) }
	sort.Slice(sortedGenres, func(i, j int) bool { return sortedGenres[i].Count > sortedGenres[j].Count })
	for i, s := range sortedGenres { if i >= 5 { break }; fmt.Printf("  - %-15s: %d shows\n", s.Name, s.Count) }
}

// --- Collection Pipeline (Using TVMaze) ---

func buildShowDatabase() (ShowDB, error) {
	db := NewShowDatabase()
	client := NewTVmazeClient()

	// Search for popular keywords to build a diverse database
	searchQueries := []string{
		"action", "comedy", "drama", "horror", "sci-fi", "thriller",
		"doctor who", "star trek", "the office", "game of thrones", "attack on titan",
	}

	fmt.Println("Building TV show database from TVMaze API...")
	for i, query := range searchQueries {
		fmt.Printf("[%d/%d] Searching for: '%s'\n", i+1, len(searchQueries), query)
		rawResults, err := client.searchShows(query)
		if err != nil { fmt.Printf("  -> Error: %v\n", err); continue }

		added := 0
		for _, raw := range rawResults {
			show := raw.Show
			// Process and normalize data from the API
			showInfo := ShowInfo{
				ID:          "tvmaze-" + strconv.Itoa(show.ID),
				Title:       show.Name,
				Year:        extractYear(show.Premiered),
				Description: cleanHTML(show.Summary),
				Genres:      show.Genres,
				Rating:      show.Rating.Average,
				Source:      "TVMaze",
				LastUpdated: time.Now().Format(time.RFC3339),
			}
			if db.Add(showInfo) == nil { added++ }
		}
		fmt.Printf("  -> Found %d shows, added %d new entries.\n", len(rawResults), added)
		time.Sleep(500 * time.Millisecond) // Rate limiting
	}

	db.LastUpdated = time.Now()
	fmt.Printf("\nDatabase building complete! Total unique shows: %d\n", db.TotalCount)
	return db, nil
}

// --- TVMaze Client Implementation ---

func NewTVmazeClient() *TVmazeClient {
	return &TVmazeClient{BaseURL: "https://api.tvmaze.com", HTTPClient: &http.Client{Timeout: 10 * time.Second}}
}
func (c *TVmazeClient) searchShows(query string) ([]TVMazeSearchWrapper, error) {
	url := fmt.Sprintf("%s/search/shows?q=%s", c.BaseURL, url.QueryEscape(query)); resp, err := c.HTTPClient.Get(url); if err != nil { return nil, err }; defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return nil, fmt.Errorf("bad status: %d", resp.StatusCode) }
	var sr []TVMazeSearchWrapper; if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil { return nil, err }; return sr, nil
}
func extractYear(dateStr string) int {
	if len(dateStr) >= 4 { year, _ := strconv.Atoi(dateStr[:4]); return year }; return 0
}
func cleanHTML(s string) string {
	s = strings.ReplaceAll(s, "<p>", ""); s = strings.ReplaceAll(s, "</p>", ""); s = strings.ReplaceAll(s, "<b>", ""); s = strings.ReplaceAll(s, "</b>", ""); s = strings.ReplaceAll(s, "<i>", ""); s = strings.ReplaceAll(s, "</i>", ""); return s
}


// --- Main Execution ---

func main() {
	fmt.Println("=== TV Show Database Builder ===")

	// 1. COLLECT: Build the database by fetching from the API.
	db, err := buildShowDatabase()
	if err != nil {
		fmt.Printf("\nError building database: %v\n", err)
		return
	}

	// 2. REPORT: Show detailed statistics on the collected data.
	db.PrintStatistics()

	// 3. QUERY: Provide an interface to test the database search functions.
	fmt.Println("\n=== Testing Search Functions ===")
	fmt.Println("\nSearching for 'star trek':")
	results, _ := db.Search("star trek")
	sort.Slice(results, func(i, j int) bool { return results[i].Year < results[j].Year }) // Sort by year
	for i, show := range results { if i < 5 { fmt.Printf("  - %s (%d)\n", show.Title, show.Year) } }

	fmt.Println("\nShows in genre 'Drama':")
	genreShows, _ := db.GetByGenre("Drama")
	sort.Slice(genreShows, func(i, j int) bool { return genreShows[i].Rating > genreShows[j].Rating }) // Sort by rating
	for i, show := range genreShows { if i < 5 { fmt.Printf("  - %s (Rating: %.1f)\n", show.Title, show.Rating) } }

	// 4. STORE: Save the final, populated database to a structured JSON file.
	filename := "tvshow_database.json"
	fmt.Printf("\nSaving database to %s...\n", filename)
	if err := db.Save(filename); err != nil {
		fmt.Printf("Error saving database: %v\n", err)
		return
	}
	fileInfo, _ := os.Stat(filename)
	fmt.Printf("✓ Database saved successfully! (Size: %d KB)\n", fileInfo.Size()/1024)
}