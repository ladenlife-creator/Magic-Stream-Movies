package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/ladenlife-creator/Magic-Stream-Movies/Server/MagicStreamServer/database"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: .env not found, using env vars")
	}

	client := database.Connect()
	if client == nil {
		log.Fatal("Failed to connect to MongoDB")
	}
	defer client.Disconnect(context.Background())

	dbName := os.Getenv("DATABASE_NAME")
	if dbName == "" {
		dbName = "magic-stream-movies"
	}
	db := client.Database(dbName)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Seed genres
	genres := []bson.M{
		{"genre_id": 1, "genre_name": "Action"},
		{"genre_id": 2, "genre_name": "Comedy"},
		{"genre_id": 3, "genre_name": "Drama"},
		{"genre_id": 4, "genre_name": "Sci-Fi"},
		{"genre_id": 5, "genre_name": "Thriller"},
		{"genre_id": 6, "genre_name": "Romance"},
		{"genre_id": 7, "genre_name": "Horror"},
		{"genre_id": 8, "genre_name": "Animation"},
	}
	genreDocs := make([]interface{}, len(genres))
	for i, g := range genres {
		genreDocs[i] = g
	}
	if _, err := db.Collection("genres").InsertMany(ctx, genreDocs); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			log.Println("Genres already exist, skipping...")
		} else {
			log.Printf("Genres insert: %v", err)
		}
	} else {
		fmt.Println("✓ Genres seeded")
	}

	// Seed rankings
	rankings := []bson.M{
		{"ranking_value": 1, "ranking_name": "Excellent"},
		{"ranking_value": 2, "ranking_name": "Good"},
		{"ranking_value": 3, "ranking_name": "Average"},
		{"ranking_value": 4, "ranking_name": "Below Average"},
		{"ranking_value": 5, "ranking_name": "Poor"},
	}
	rankingDocs := make([]interface{}, len(rankings))
	for i, r := range rankings {
		rankingDocs[i] = r
	}
	if _, err := db.Collection("rankings").InsertMany(ctx, rankingDocs); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			log.Println("Rankings already exist, skipping...")
		} else {
			log.Printf("Rankings insert: %v", err)
		}
	} else {
		fmt.Println("✓ Rankings seeded")
	}

	// Seed movies
	movies := []bson.M{
		{
			"imdb_id":     "tt0133093",
			"title":       "The Matrix",
			"poster_path": "https://m.media-amazon.com/images/M/MV5BNzQzOTk3OTAtNDQ0Zi00ZTVkLWI0MTEtMDllZjNkYzNjNTc4L2ltYWdlXkEyXkFqcGdeQXVyNjU0OTQ0OTY@._V1_SX300.jpg",
			"youtube_id":  "vKQi3bBA1y8",
			"genre": []bson.M{
				{"genre_id": 1, "genre_name": "Action"},
				{"genre_id": 4, "genre_name": "Sci-Fi"},
			},
			"admin_review": "",
			"ranking": bson.M{"ranking_value": 2, "ranking_name": "Good"},
		},
		{
			"imdb_id":     "tt1375666",
			"title":       "Inception",
			"poster_path": "https://m.media-amazon.com/images/M/MV5BMjAxMzY3NjcxNF5BMl5BanBnXkFtZTcwNTI5OTM0Mw@@._V1_SX300.jpg",
			"youtube_id":  "YoHD9XEInc0",
			"genre": []bson.M{
				{"genre_id": 1, "genre_name": "Action"},
				{"genre_id": 4, "genre_name": "Sci-Fi"},
				{"genre_id": 5, "genre_name": "Thriller"},
			},
			"admin_review": "",
			"ranking": bson.M{"ranking_value": 1, "ranking_name": "Excellent"},
		},
		{
			"imdb_id":     "tt0111161",
			"title":       "The Shawshank Redemption",
			"poster_path": "https://m.media-amazon.com/images/M/MV5BNDE3ODcxYzMtY2YzZC00NmNkLWJiNDEtZDViZWM2MzIxZDYwXkEyXkFqcGdeQXVyNjAwNDUxODI@._V1_SX300.jpg",
			"youtube_id":  "6hB3S9bIaco",
			"genre": []bson.M{
				{"genre_id": 3, "genre_name": "Drama"},
			},
			"admin_review": "",
			"ranking": bson.M{"ranking_value": 1, "ranking_name": "Excellent"},
		},
		{
			"imdb_id":     "tt0137523",
			"title":       "Fight Club",
			"poster_path": "https://m.media-amazon.com/images/M/MV5BNDIzNDU0YzEtYzE5NS00YTA5LTg2YzItYzEyYWQ4OGYzYzU0XkEyXkFqcGdeQXVyNzkwMjQ5NzM@._V1_SX300.jpg",
			"youtube_id":  "SUXWAEX2jlg",
			"genre": []bson.M{
				{"genre_id": 1, "genre_name": "Action"},
				{"genre_id": 3, "genre_name": "Drama"},
				{"genre_id": 5, "genre_name": "Thriller"},
			},
			"admin_review": "",
			"ranking": bson.M{"ranking_value": 2, "ranking_name": "Good"},
		},
		{
			"imdb_id":     "tt0068646",
			"title":       "The Godfather",
			"poster_path": "https://m.media-amazon.com/images/M/MV5BM2MyNjYxNmUtYTAwNi00MTYxLWJmNWYtYjZlYjJlYmZjOWY4XkEyXkFqcGdeQXVyNzkwMjQ5NzM@._V1_SX300.jpg",
			"youtube_id":  "sY1S34973zA",
			"genre": []bson.M{
				{"genre_id": 3, "genre_name": "Drama"},
				{"genre_id": 5, "genre_name": "Thriller"},
			},
			"admin_review": "",
			"ranking": bson.M{"ranking_value": 1, "ranking_name": "Excellent"},
		},
	}
	movieDocs := make([]interface{}, len(movies))
	for i, m := range movies {
		movieDocs[i] = m
	}
	if _, err := db.Collection("movies").InsertMany(ctx, movieDocs); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			log.Println("Some movies may already exist (duplicate imdb_id), skipping...")
		} else {
			log.Printf("Movies insert: %v", err)
		}
	} else {
		fmt.Println("✓ Movies seeded")
	}

	fmt.Println("\n✅ Database seeded successfully!")
}
