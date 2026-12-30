// cmd/spike ทดลองส่งรูป 1 รูปให้ Gemini ผ่าน internal/ai แล้วพิมพ์ claims ที่ได้ ยังไม่ต่อกับ API จริง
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
		return "", fmt.Errorf("นามสกุลไฟล์ไม่รองรับ (รองรับ jpeg/png/webp เท่านั้น): %s", path)
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/spike <path-to-image>")
	}
	imagePath := os.Args[1]

	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("spike: ไม่พบ ../.env ใช้ environment variable ที่มีอยู่แทน: %v", err)
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatalf("spike: ไม่พบ GEMINI_API_KEY ใน environment")
	}
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		log.Fatalf("spike: ไม่พบ GEMINI_MODEL ใน environment")
	}

	mimeType, err := mimeTypeFor(imagePath)
	if err != nil {
		log.Fatalf("spike: %v", err)
	}

	imageBytes, err := os.ReadFile(imagePath)
	if err != nil {
		log.Fatalf("spike: อ่านไฟล์รูปไม่สำเร็จ: %v", err)
	}

	analyzer, err := ai.NewGeminiAnalyzer(apiKey, model)
	if err != nil {
		log.Fatalf("spike: สร้าง analyzer ไม่สำเร็จ: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	start := time.Now()
	result, err := analyzer.Analyze(ctx, imageBytes, mimeType)
	elapsed := time.Since(start)
	if err != nil {
		log.Fatalf("spike: เรียก Gemini ไม่สำเร็จ (ใช้เวลา %s): %v", elapsed, err)
	}

	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("spike: marshal ผลลัพธ์ไม่สำเร็จ: %v", err)
	}

	fmt.Println(string(out))
	fmt.Printf("\n--- ใช้เวลา: %s ---\n", elapsed)
}
