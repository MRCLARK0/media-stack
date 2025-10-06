package trakt

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	httpClient   *http.Client
	clientID     string
	clientSecret string
	accessToken  string
}

func NewClient(clientID, clientSecret, accessToken string) *Client {
	return &Client{
		httpClient:   &http.Client{Timeout: 10 * time.Second},
		clientID:     clientID,
		clientSecret: clientSecret,
		accessToken:  accessToken,
	}
}

type WatchlistItem struct {
	Type  string `json:"type"`
	Movie struct {
		Title string `json:"title"`
		IDs   struct {
			IMDB string `json:"imdb"`
			TMDB int    `json:"tmdb"`
		} `json:"ids"`
	} `json:"movie"`
	Show struct {
		Title string `json:"title"`
		IDs   struct {
			IMDB string `json:"imdb"`
			TVDB int    `json:"tvdb"`
		} `json:"ids"`
	} `json:"show"`
}

func (c *Client) FetchWatchlist(username string) ([]WatchlistItem, error) {
	url := fmt.Sprintf("https://api.trakt.tv/users/%s/watchlist", username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("trakt-api-version", "2")
	req.Header.Set("trakt-api-key", c.clientID)
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch watchlist: %s", resp.Status)
	}

	var items []WatchlistItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
