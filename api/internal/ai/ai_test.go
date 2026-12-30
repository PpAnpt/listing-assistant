package ai

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/genai"
)

func TestMockAnalyzer(t *testing.T) {
	result, err := NewMockAnalyzer().Analyze(context.Background(), []byte("fake"), "image/jpeg")
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if result.Category != "phone" {
		t.Errorf("Category = %q, want phone", result.Category)
	}
	if len(result.Claims) == 0 {
		t.Errorf("Claims is empty")
	}
	for _, c := range result.Claims {
		if c.Field == "" || c.Value == "" {
			t.Errorf("claim has empty field/value: %+v", c)
		}
	}
}

func TestNewFromEnv(t *testing.T) {
	t.Run("empty AI_MODE defaults to mock", func(t *testing.T) {
		t.Setenv("AI_MODE", "")
		a, err := NewFromEnv()
		if err != nil {
			t.Fatalf("NewFromEnv() error = %v", err)
		}
		if _, ok := a.(*MockAnalyzer); !ok {
			t.Errorf("got %T, want *MockAnalyzer", a)
		}
	})

	t.Run("mock", func(t *testing.T) {
		t.Setenv("AI_MODE", "mock")
		a, err := NewFromEnv()
		if err != nil {
			t.Fatalf("NewFromEnv() error = %v", err)
		}
		if _, ok := a.(*MockAnalyzer); !ok {
			t.Errorf("got %T, want *MockAnalyzer", a)
		}
	})

	t.Run("gemini with full config", func(t *testing.T) {
		t.Setenv("AI_MODE", "gemini")
		t.Setenv("GEMINI_API_KEY", "test-key")
		t.Setenv("GEMINI_MODEL", "test-model")
		a, err := NewFromEnv()
		if err != nil {
			t.Fatalf("NewFromEnv() error = %v", err)
		}
		if _, ok := a.(*GeminiAnalyzer); !ok {
			t.Errorf("got %T, want *GeminiAnalyzer", a)
		}
	})

	t.Run("gemini missing GEMINI_API_KEY errors", func(t *testing.T) {
		t.Setenv("AI_MODE", "gemini")
		t.Setenv("GEMINI_API_KEY", "")
		t.Setenv("GEMINI_MODEL", "test-model")
		if _, err := NewFromEnv(); err == nil {
			t.Fatalf("NewFromEnv() error = nil, want an error")
		}
	})

	t.Run("gemini missing GEMINI_MODEL errors", func(t *testing.T) {
		t.Setenv("AI_MODE", "gemini")
		t.Setenv("GEMINI_API_KEY", "test-key")
		t.Setenv("GEMINI_MODEL", "")
		if _, err := NewFromEnv(); err == nil {
			t.Fatalf("NewFromEnv() error = nil, want an error")
		}
	})

	t.Run("unknown AI_MODE errors, no silent fallback", func(t *testing.T) {
		t.Setenv("AI_MODE", "banana")
		if _, err := NewFromEnv(); err == nil {
			t.Fatalf("NewFromEnv() error = nil, want an error")
		}
	})
}

// textResponse builds a *genai.GenerateContentResponse whose Text() returns the given text
func textResponse(text string) *genai.GenerateContentResponse {
	return &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{Content: &genai.Content{Parts: []*genai.Part{{Text: text}}}},
		},
	}
}

const validJSON = `{"category":"phone","claims":[{"field":"item_type","value":"Phone","source":"visible","evidence":"screen visible"}]}`

// fakeGenerate plays back prepared responses/errors one at a time, in call order
type fakeGenerate struct {
	calls     int
	responses []*genai.GenerateContentResponse
	errs      []error
}

func (f *fakeGenerate) call(ctx context.Context, model string, contents []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
	i := f.calls
	f.calls++
	return f.responses[i], f.errs[i]
}

func newTestAnalyzer(fake *fakeGenerate) *GeminiAnalyzer {
	return &GeminiAnalyzer{model: "test-model", callTimeout: time.Second, generate: fake.call}
}

func TestGeminiAnalyzer_SuccessOnFirstAttempt(t *testing.T) {
	fake := &fakeGenerate{
		responses: []*genai.GenerateContentResponse{textResponse(validJSON)},
		errs:      []error{nil},
	}
	a := newTestAnalyzer(fake)

	result, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if result.Category != "phone" || len(result.Claims) != 1 {
		t.Errorf("result = %+v", result)
	}
	if fake.calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry on success)", fake.calls)
	}
}

func TestGeminiAnalyzer_RetriesOnTimeoutThenSucceeds(t *testing.T) {
	fake := &fakeGenerate{
		responses: []*genai.GenerateContentResponse{nil, textResponse(validJSON)},
		errs:      []error{context.DeadlineExceeded, nil},
	}
	a := newTestAnalyzer(fake)

	result, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if result.Category != "phone" {
		t.Errorf("result = %+v", result)
	}
	if fake.calls != 2 {
		t.Errorf("calls = %d, want 2", fake.calls)
	}
}

func TestGeminiAnalyzer_TimeoutOnBothAttemptsReturnsAITimeout(t *testing.T) {
	fake := &fakeGenerate{
		responses: []*genai.GenerateContentResponse{nil, nil},
		errs:      []error{context.DeadlineExceeded, context.DeadlineExceeded},
	}
	a := newTestAnalyzer(fake)

	_, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
	assertAIError(t, err, CodeTimeout)
	if fake.calls != 2 {
		t.Errorf("calls = %d, want 2", fake.calls)
	}
}

func TestGeminiAnalyzer_RetriesOnGenericErrorThenSucceeds(t *testing.T) {
	fake := &fakeGenerate{
		responses: []*genai.GenerateContentResponse{nil, textResponse(validJSON)},
		errs:      []error{errors.New("network blip"), nil},
	}
	a := newTestAnalyzer(fake)

	_, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if fake.calls != 2 {
		t.Errorf("calls = %d, want 2", fake.calls)
	}
}

func TestGeminiAnalyzer_BadKeyOrRequestDoesNotRetry(t *testing.T) {
	for _, code := range []int{400, 401, 403} {
		fake := &fakeGenerate{
			responses: []*genai.GenerateContentResponse{nil},
			errs:      []error{genai.APIError{Code: code, Message: "bad"}},
		}
		a := newTestAnalyzer(fake)

		_, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
		assertAIError(t, err, CodeUnavailable)
		if fake.calls != 1 {
			t.Errorf("code %d: calls = %d, want 1 (no retry)", code, fake.calls)
		}
	}
}

func TestGeminiAnalyzer_ParentContextCanceledDuringCallDoesNotRetry(t *testing.T) {
	fake := &fakeGenerate{
		responses: []*genai.GenerateContentResponse{nil},
		errs:      []error{context.Canceled},
	}
	a := newTestAnalyzer(fake)

	_, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
	assertAIError(t, err, CodeUnavailable)
	if fake.calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry)", fake.calls)
	}
}

func TestGeminiAnalyzer_ParentContextAlreadyCanceledSkipsCall(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fake := &fakeGenerate{responses: []*genai.GenerateContentResponse{nil}, errs: []error{nil}}
	a := newTestAnalyzer(fake)

	_, err := a.Analyze(ctx, []byte("fake"), "image/jpeg")
	assertAIError(t, err, CodeUnavailable)
	if fake.calls != 0 {
		t.Errorf("calls = %d, want 0 (should not call Gemini at all)", fake.calls)
	}
}

func TestGeminiAnalyzer_BadOutputRetriesThenFails(t *testing.T) {
	fake := &fakeGenerate{
		responses: []*genai.GenerateContentResponse{textResponse("not json"), textResponse("still not json")},
		errs:      []error{nil, nil},
	}
	a := newTestAnalyzer(fake)

	_, err := a.Analyze(context.Background(), []byte("fake"), "image/jpeg")
	assertAIError(t, err, CodeBadOutput)
	if fake.calls != 2 {
		t.Errorf("calls = %d, want 2", fake.calls)
	}
}

func assertAIError(t *testing.T, err error, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want *Error with code %q", wantCode)
	}
	var aiErr *Error
	if !errors.As(err, &aiErr) {
		t.Fatalf("err = %v (%T), want *ai.Error", err, err)
	}
	if aiErr.Code != wantCode {
		t.Errorf("code = %q, want %q", aiErr.Code, wantCode)
	}
}

// Gemini reports its own deadline as an API error, not as context.DeadlineExceeded.
func TestGeminiAnalyzer_APIDeadlineExceededIsAITimeout(t *testing.T) {
	cases := map[string]genai.APIError{
		"code and status": {Code: 504, Status: "DEADLINE_EXCEEDED"},
		"code only":       {Code: 504},
		"status only":     {Status: "DEADLINE_EXCEEDED"},
	}
	for name, apiErr := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeGenerate{
				responses: []*genai.GenerateContentResponse{nil, nil},
				errs:      []error{apiErr, apiErr},
			}

			_, err := newTestAnalyzer(fake).Analyze(context.Background(), []byte("fake"), "image/jpeg")
			assertAIError(t, err, CodeTimeout)
			if fake.calls != 2 {
				t.Errorf("calls = %d, want 2 (still retried)", fake.calls)
			}
		})
	}
}
