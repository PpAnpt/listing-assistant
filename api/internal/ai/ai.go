// Package ai เรียก AI มาอ่านรูปแล้วตอบ category + claims ดิบ (ยังไม่ผ่านกฎฝั่ง backend)
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/genai"
)

// Claim คือ claim ดิบที่ AI ตอบมา ก่อนผ่าน internal/rules
type Claim struct {
	Field    string
	Value    string
	Source   string
	Evidence *string
}

// DraftResult คือผลจาก Analyzer หนึ่งครั้ง
type DraftResult struct {
	Category string
	Claims   []Claim
}

// Analyzer วิเคราะห์รูป 1 รูปแล้วตอบ category + claims ดิบ
type Analyzer interface {
	Analyze(ctx context.Context, image []byte, mimeType string) (*DraftResult, error)
}

// รหัส error ตาม docs/api.md หัวข้อ Errors
const (
	CodeBadOutput   = "ai_bad_output"
	CodeUnavailable = "ai_unavailable"
	CodeTimeout     = "ai_timeout"
)

// Error คือ error จาก Analyzer ที่ map เข้ารหัสใน docs/api.md ได้ตรง ๆ
type Error struct {
	Code string
	Err  error
	// permanent = true แปลว่าไม่ต้อง retry ต่อ (key/request ผิด หรือ context หลักถูกยกเลิก)
	permanent bool
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Code
	}
	return fmt.Sprintf("%s: %v", e.Code, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// NewFromEnv สร้าง Analyzer ตาม AI_MODE ไม่มี fallback เงียบ ๆ ถ้า AI_MODE ไม่รู้จักหรือ setup ไม่ครบให้ error
func NewFromEnv() (Analyzer, error) {
	switch mode := os.Getenv("AI_MODE"); mode {
	case "mock":
		return NewMockAnalyzer(), nil
	case "gemini":
		apiKey := os.Getenv("GEMINI_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("ai: GEMINI_API_KEY is required when AI_MODE=gemini")
		}
		model := os.Getenv("GEMINI_MODEL")
		if model == "" {
			return nil, fmt.Errorf("ai: GEMINI_MODEL is required when AI_MODE=gemini")
		}
		return NewGeminiAnalyzer(apiKey, model)
	default:
		return nil, fmt.Errorf("ai: unknown AI_MODE %q (must be \"mock\" or \"gemini\")", mode)
	}
}

// ---- Mock ----

// MockAnalyzer ตอบ claims คงที่ (ตรงกับ docs/fixtures/draft.json) ไม่ยิงเน็ตเลย
type MockAnalyzer struct{}

func NewMockAnalyzer() *MockAnalyzer { return &MockAnalyzer{} }

func (*MockAnalyzer) Analyze(ctx context.Context, image []byte, mimeType string) (*DraftResult, error) {
	itemTypeEvidence := "Body has a screen and a rear camera"
	brandEvidence := "Samsung logo on the back cover"
	colorEvidence := "Back cover is black"
	defectEvidence := "Mark visible on the bottom corner of the back cover"

	return &DraftResult{
		Category: "phone",
		Claims: []Claim{
			{Field: "item_type", Value: "Mobile phone", Source: "visible", Evidence: &itemTypeEvidence},
			{Field: "brand", Value: "Samsung", Source: "visible", Evidence: &brandEvidence},
			{Field: "model", Value: "Galaxy A54", Source: "inferred", Evidence: nil},
			{Field: "color", Value: "Black", Source: "visible", Evidence: &colorEvidence},
			{Field: "defect", Value: "Scratch on the bottom corner", Source: "visible", Evidence: &defectEvidence},
		},
	}, nil
}

// ---- Gemini ----

const defaultCallTimeout = 30 * time.Second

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

// generateContentFunc คือลายเซ็นของ client.Models.GenerateContent แยกไว้เพื่อสลับเป็น func ปลอมตอนเทสต์
type generateContentFunc func(ctx context.Context, model string, contents []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error)

// GeminiAnalyzer เรียก Gemini จริง มี timeout ต่อรอบ และ retry 1 ครั้งถ้าพังแบบ retry ได้
type GeminiAnalyzer struct {
	model       string
	callTimeout time.Duration
	generate    generateContentFunc
}

func NewGeminiAnalyzer(apiKey, model string) (*GeminiAnalyzer, error) {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("ai: create gemini client: %w", err)
	}
	return &GeminiAnalyzer{
		model:       model,
		callTimeout: defaultCallTimeout,
		generate:    client.Models.GenerateContent,
	}, nil
}

const maxAttempts = 2 // 1 ครั้งแรก + retry 1 ครั้ง

func (a *GeminiAnalyzer) Analyze(ctx context.Context, image []byte, mimeType string) (*DraftResult, error) {
	contents := []*genai.Content{
		genai.NewContentFromParts([]*genai.Part{
			genai.NewPartFromBytes(image, mimeType),
			genai.NewPartFromText(prompt),
		}, genai.RoleUser),
	}
	config := &genai.GenerateContentConfig{
		ResponseMIMEType:   "application/json",
		ResponseJsonSchema: responseSchema(),
	}

	var lastErr *Error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, &Error{Code: classifyCtxCode(err), Err: err, permanent: true}
		}

		result, aiErr := a.attempt(ctx, contents, config)
		if aiErr == nil {
			return result, nil
		}
		lastErr = aiErr
		if aiErr.permanent {
			return nil, aiErr
		}
	}
	return nil, lastErr
}

func (a *GeminiAnalyzer) attempt(ctx context.Context, contents []*genai.Content, config *genai.GenerateContentConfig) (*DraftResult, *Error) {
	attemptCtx, cancel := context.WithTimeout(ctx, a.callTimeout)
	defer cancel()

	resp, err := a.generate(attemptCtx, a.model, contents, config)
	if err != nil {
		return nil, classifyCallErr(err)
	}
	return parseResponse(resp.Text())
}

// classifyCallErr แปล error จากการเรียก Gemini เป็น ai_bad_output/ai_unavailable/ai_timeout
// และตัดสินว่า retry ได้ไหม (key/request ผิด หรือ context ถูกยกเลิก = permanent)
func classifyCallErr(err error) *Error {
	var apiErr genai.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case 400, 401, 403:
			return &Error{Code: CodeUnavailable, Err: err, permanent: true}
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{Code: CodeTimeout, Err: err}
	}
	if errors.Is(err, context.Canceled) {
		return &Error{Code: CodeUnavailable, Err: err, permanent: true}
	}
	return &Error{Code: CodeUnavailable, Err: err}
}

func classifyCtxCode(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeTimeout
	}
	return CodeUnavailable
}

func parseResponse(text string) (*DraftResult, *Error) {
	var raw struct {
		Category string `json:"category"`
		Claims   []struct {
			Field    string  `json:"field"`
			Value    string  `json:"value"`
			Source   string  `json:"source"`
			Evidence *string `json:"evidence"`
		} `json:"claims"`
	}
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return nil, &Error{Code: CodeBadOutput, Err: fmt.Errorf("parse response: %w", err)}
	}

	claims := make([]Claim, 0, len(raw.Claims))
	for _, c := range raw.Claims {
		claims = append(claims, Claim{
			Field:    strings.TrimSpace(c.Field),
			Value:    c.Value,
			Source:   strings.TrimSpace(c.Source),
			Evidence: c.Evidence,
		})
	}
	return &DraftResult{Category: strings.TrimSpace(raw.Category), Claims: claims}, nil
}
