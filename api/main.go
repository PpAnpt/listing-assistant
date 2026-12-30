package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"listing-assistant/api/internal/httpapi"
	"listing-assistant/api/internal/store"
)

func main() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("main: ไม่พบ ../.env ใช้ environment variable ที่มีอยู่แทน: %v", err)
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

	ctx := context.Background()
	db, err := store.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("main: เชื่อมต่อฐานข้อมูลไม่สำเร็จ: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(ctx); err != nil {
		log.Fatalf("main: migrate ไม่สำเร็จ: %v (เช็กว่า Postgres พร้อมหรือยัง ลองรัน `docker compose up -d`)", err)
	}

	server := httpapi.NewServer(db, aiMode)

	log.Printf("main: listening on :%s (aiMode=%s)", port, aiMode)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatalf("main: server error: %v", err)
	}
}
