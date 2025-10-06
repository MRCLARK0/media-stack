package tmdb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type TMDbClient struct {
	apiKey string
}

func NewClient() *TMDbClient {
	return &TMDbClient{
		apiKey: os.Getenv("TMDB_API_KEY"),
	}
}

type SearchResponse struct {
	Results []struct {
		ID        int    `json:"id"`
		MediaType string `json:"media_type"`
		Title     string `json:"title"`
		Name      string `json:"name"`
	} `json:"results"`
}

func (c *TMDbClient) Lookup(imdbID string) (string, int, error) {
	url := fmt.Sprintf("https://api.themoviedb.org/3/find/%s?api_key=%s&external_source=imdb_id", imdbID, c.apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	var data map[string][]map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", 0, err
	}

	// Check each known type
	if movies, ok := data["movie_results"]; ok && len(movies) > 0 {
		id := int(movies[0]["id"].(float64))
		return "movie", id, nil
	}

	if tv, ok := data["tv_results"]; ok && len(tv) > 0 {
		id := int(tv[0]["id"].(float64))
		return "tv", id, nil
	}

	return "", 0, fmt.Errorf("no match found for %s", imdbID)
}
