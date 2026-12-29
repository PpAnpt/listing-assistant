package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"listing-assistant/api/internal/ai"
	"listing-assistant/api/internal/httpapi"
	"listing-assistant/api/internal/store"
)

func main() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("main: ../.env not found, falling back to existing environment variables: %v", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	aiMode := os.Getenv("AI_MODE")
	if aiMode == "" {
		aiMode = "mock"
	}

	analyzer, err := ai.NewFromEnv()
	if err != nil {
		log.Fatalf("main: ai.NewFromEnv: %v", err)
	}

	ctx := context.Background()
	db, err := store.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("main: failed to connect to the database: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(ctx); err != nil {
		log.Fatalf("main: migrate failed: %v (check whether Postgres is up, try `docker compose up -d`)", err)
	}

	server := httpapi.NewServer(db, analyzer, aiMode, os.Getenv("GEMINI_MODEL"))

	log.Printf("main: listening on :%s (aiMode=%s)", port, aiMode)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatalf("main: server error: %v", err)
	}
}
