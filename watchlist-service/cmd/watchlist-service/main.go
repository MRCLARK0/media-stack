package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"watchlist/internal/storage"
	"watchlist/internal/trakt"
)

func main() {
	fmt.Println("Starting Watchlist Service...")

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded - assume env vars are set")
	}

	clientID := os.Getenv("TRAKT_CLIENT_ID")
	clientSecret := os.Getenv("TRAKT_CLIENT_SECRET")
	accessToken := os.Getenv("TRAKT_ACCESS_TOKEN")

	if clientID == "" || accessToken == "" {
		log.Fatal("Must set TRAKT_CLIENT_ID and TRAKT_ACCESS_TOKEN")
	}

	client := trakt.NewClient(clientID, clientSecret, accessToken)

	user := "admetus"
	items, err := client.FetchWatchlist(user)
	if err != nil {
		log.Fatalf("Error fetching Trakt watchlist: %v", err)
	}

	fmt.Printf("Found %d items in watchlist:\n", len(items))
	for _, wi := range items {
		if wi.Movie.Title != "" {
			fmt.Printf("Movie: %s (IMDB: %s, TMDB: %d)\n",
				wi.Movie.Title, wi.Movie.IDs.IMDB, wi.Movie.IDs.TMDB)
		}
		if wi.Show.Title != "" {
			fmt.Printf("Show: %s (IMDB: %s, TVDB: %d)\n",
				wi.Show.Title, wi.Show.IDs.IMDB, wi.Show.IDs.TVDB)
		}
	}

	if err := storage.SaveJSON("watchlist_snapshot.json", items); err != nil {
		log.Fatalf("Failed to save watchlist: %v", err)
	}
	fmt.Println("Watchlist saved to watchlist_snapshot.json")
}
