// cmd/spike ทดลองส่งรูป 1 รูปให้ Gemini แล้วพิมพ์ claims ที่ได้ (ภาษาอังกฤษ) ยังไม่ต่อกับ API จริง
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
	"google.golang.org/genai"
)

const timeout = 30 * time.Second

const prompt = `Look at this photo of a secondhand item and summarize it as JSON matching the given schema.

Rules:
- Only report what is visible in the photo (source=visible) or what can be reasonably inferred from what is visible (source=inferred). Never guess without basis.
- Never claim the item is authentic, genuine, fully working, works properly, has no defects, has never been repaired, is like new, or is in 100% condition — a photo alone cannot confirm any of that.
- field=defect: only include damage that is actually visible in the photo, e.g. scratches, dents, cracks, stains. If no defect is visible, do not create this claim.
- field=item_type, brand, color, material: always include these whenever they are visible in the photo. If not visible or uncertain, do not guess — do not create that claim.
- evidence: briefly describe what in the photo supports the value. If source=inferred, also explain the reasoning.
- Write all text (value, evidence) in English.
- category must be one of the given enum values only.
- Respond with JSON only, no other explanation.`

var claimFields = []string{
	"item_type", "brand", "model", "color", "material", "defect", "accessory",
}

var categories = []string{"phone", "camera", "computer", "clothing", "book", "other"}

func responseSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"category": map[string]any{
				"type": "string",
				"enum": categories,
			},
			"claims": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"field": map[string]any{
							"type": "string",
							"enum": claimFields,
						},
						"value": map[string]any{"type": "string"},
						"source": map[string]any{
							"type": "string",
							"enum": []string{"visible", "inferred"},
						},
						"evidence": map[string]any{
							"anyOf": []map[string]any{
								{"type": "string"},
								{"type": "null"},
							},
						},
					},
					"required":             []string{"field", "value", "source", "evidence"},
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"category", "claims"},
		"additionalProperties": false,
	}
}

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

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatalf("spike: สร้าง client ไม่สำเร็จ: %v", err)
	}

	contents := []*genai.Content{
		genai.NewContentFromParts([]*genai.Part{
			genai.NewPartFromBytes(imageBytes, mimeType),
			genai.NewPartFromText(prompt),
		}, genai.RoleUser),
	}

	config := &genai.GenerateContentConfig{
		ResponseMIMEType:   "application/json",
		ResponseJsonSchema: responseSchema(),
	}

	start := time.Now()
	resp, err := client.Models.GenerateContent(ctx, model, contents, config)
	elapsed := time.Since(start)
	if err != nil {
		log.Fatalf("spike: เรียก Gemini ไม่สำเร็จ (ใช้เวลา %s): %v", elapsed, err)
	}

	var pretty any
	if err := json.Unmarshal([]byte(resp.Text()), &pretty); err != nil {
		log.Fatalf("spike: AI ตอบไม่เป็น JSON ที่ parse ได้: %v\nraw: %s", err, resp.Text())
	}
	out, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		log.Fatalf("spike: marshal ผลลัพธ์ไม่สำเร็จ: %v", err)
	}

	fmt.Println(string(out))
	fmt.Printf("\n--- ใช้เวลา: %s ---\n", elapsed)
}
