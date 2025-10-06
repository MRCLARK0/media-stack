package imdb

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

type IMDbClient struct {
	httpClient *http.Client
}

func NewClient() *IMDbClient {
	return &IMDbClient{
		httpClient: &http.Client{},
	}
}

type WatchlistItem struct {
	Title  string
	IMDbID string
}

func (c *IMDbClient) FetchWatchlist(url string) ([]WatchlistItem, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	html := string(body)

	// TEMP: show a preview for debugging
	fmt.Println("----- HTML PREVIEW -----")
	if len(html) > 1000 {
		fmt.Println(html[:1000]) // first 1000 chars
	} else {
		fmt.Println(html)
	}
	fmt.Println("----- END PREVIEW -----")

	re := regexp.MustCompile(`<a href="/title/(tt\d+)/[^"]*"[^>]*>([^<]+)</a>`)
	matches := re.FindAllStringSubmatch(html, -1)

	items := []WatchlistItem{}
	seen := make(map[string]bool)

	for _, m := range matches {
		imdbID := m[1]
		title := strings.TrimSpace(m[2])

		if !seen[imdbID] {
			seen[imdbID] = true
			items = append(items, WatchlistItem{
				Title:  title,
				IMDbID: imdbID,
			})
		}
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("no items found in watchlist")
	}

	return items, nil
}
