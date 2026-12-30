// cmd/spike sends one photo to Gemini through internal/ai and prints the resulting claims; not wired to the real API yet
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"listing-assistant/api/internal/ai"
)

const timeout = 30 * time.Second

func mimeTypeFor(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return "image/jpeg", nil
	case ".png":
		return "image/png", nil
	case ".webp":
		return "image/webp", nil
	default:
		return "", fmt.Errorf("unsupported file extension (only jpeg/png/webp are supported): %s", path)
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/spike <path-to-image>")
	}
	imagePath := os.Args[1]

	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("spike: ../.env not found, falling back to existing environment variables: %v", err)
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatalf("spike: GEMINI_API_KEY not found in environment")
	}
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		log.Fatalf("spike: GEMINI_MODEL not found in environment")
	}

	mimeType, err := mimeTypeFor(imagePath)
	if err != nil {
		log.Fatalf("spike: %v", err)
	}

	imageBytes, err := os.ReadFile(imagePath)
	if err != nil {
		log.Fatalf("spike: failed to read image file: %v", err)
	}

	analyzer, err := ai.NewGeminiAnalyzer(apiKey, model)
	if err != nil {
		log.Fatalf("spike: failed to create analyzer: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	start := time.Now()
	result, err := analyzer.Analyze(ctx, imageBytes, mimeType)
	elapsed := time.Since(start)
	if err != nil {
		log.Fatalf("spike: Gemini call failed (took %s): %v", elapsed, err)
	}

	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("spike: failed to marshal result: %v", err)
	}

	fmt.Println(string(out))
	fmt.Printf("\n--- took: %s ---\n", elapsed)
}
