package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/store"
)

const fakeUserID = "11111111-1111-4111-8111-000000000001"

func jsonBody(t *testing.T, v any) *strings.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	return strings.NewReader(string(b))
}

func decodeUser(t *testing.T, rec *httptest.ResponseRecorder) userResponse {
	t.Helper()
	var out userResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode user body: %v (body=%s)", err, rec.Body.String())
	}
	return out
}

func TestHandleRegister(t *testing.T) {
	t.Run("success sets a session cookie", func(t *testing.T) {
		fs := &fakeStore{
			createUserFn: func(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error) {
				if role != auth.RoleUser {
					t.Errorf("expected role %q by default, got %q", auth.RoleUser, role)
				}
				return &auth.User{ID: fakeUserID, Email: email, DisplayName: displayName, Role: role}, nil
			},
			createSessionFn: func(ctx context.Context, userID string) (string, time.Time, error) {
				return "tok123", time.Now().Add(time.Hour), nil
			},
		}
		s := NewServer(fs, nil, "mock", "")

		body := jsonBody(t, registerRequest{Email: " Seller@Example.com ", Password: "goodpassword", DisplayName: "Nok"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", body)
		rec := httptest.NewRecorder()
		s.handleRegister(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		got := decodeUser(t, rec)
		if got.Email != "seller@example.com" {
			t.Errorf("email = %q, want normalized", got.Email)
		}
		if rec.Result().Cookies()[0].Name != sessionCookieName {
			t.Error("expected a session cookie to be set")
		}
	})

	t.Run("invalid email", func(t *testing.T) {
		s := NewServer(&fakeStore{}, nil, "mock", "")
		body := jsonBody(t, registerRequest{Email: "not-an-email", Password: "goodpassword", DisplayName: "Nok"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", body)
		rec := httptest.NewRecorder()
		s.handleRegister(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec); got.Error.Code != "invalid_email" {
			t.Errorf("code = %q", got.Error.Code)
		}
	})

	t.Run("weak password", func(t *testing.T) {
		s := NewServer(&fakeStore{}, nil, "mock", "")
		body := jsonBody(t, registerRequest{Email: "seller@example.com", Password: "short", DisplayName: "Nok"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", body)
		rec := httptest.NewRecorder()
		s.handleRegister(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec); got.Error.Code != "weak_password" {
			t.Errorf("code = %q", got.Error.Code)
		}
	})

	t.Run("duplicate email", func(t *testing.T) {
		fs := &fakeStore{
			createUserFn: func(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error) {
				return nil, store.ErrEmailTaken
			},
		}
		s := NewServer(fs, nil, "mock", "")
		body := jsonBody(t, registerRequest{Email: "seller@example.com", Password: "goodpassword", DisplayName: "Nok"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", body)
		rec := httptest.NewRecorder()
		s.handleRegister(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec); got.Error.Code != "email_taken" {
			t.Errorf("code = %q", got.Error.Code)
		}
	})

	t.Run("admin bootstrap via ADMIN_EMAILS", func(t *testing.T) {
		t.Setenv("ADMIN_EMAILS", "boss@example.com, other@example.com")
		var gotRole string
		fs := &fakeStore{
			createUserFn: func(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error) {
				gotRole = role
				return &auth.User{ID: fakeUserID, Email: email, DisplayName: displayName, Role: role}, nil
			},
			createSessionFn: func(ctx context.Context, userID string) (string, time.Time, error) {
				return "tok123", time.Now().Add(time.Hour), nil
			},
		}
		s := NewServer(fs, nil, "mock", "")
		body := jsonBody(t, registerRequest{Email: "Boss@Example.com", Password: "goodpassword", DisplayName: "Boss"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", body)
		rec := httptest.NewRecorder()
		s.handleRegister(rec, req)

		if gotRole != auth.RoleAdmin {
			t.Errorf("role = %q, want %q", gotRole, auth.RoleAdmin)
		}
	})
}

func TestHandleLogin(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		fs := &fakeStore{
			verifyLoginFn: func(ctx context.Context, email, password string) (*auth.User, error) {
				return &auth.User{ID: fakeUserID, Email: email, DisplayName: "Nok", Role: auth.RoleUser}, nil
			},
			createSessionFn: func(ctx context.Context, userID string) (string, time.Time, error) {
				return "tok123", time.Now().Add(time.Hour), nil
			},
		}
		s := NewServer(fs, nil, "mock", "")
		body := jsonBody(t, loginRequest{Email: "seller@example.com", Password: "goodpassword"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
		rec := httptest.NewRecorder()
		s.handleLogin(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if rec.Result().Cookies()[0].Name != sessionCookieName {
			t.Error("expected a session cookie to be set")
		}
	})

	t.Run("wrong credentials", func(t *testing.T) {
		fs := &fakeStore{
			verifyLoginFn: func(ctx context.Context, email, password string) (*auth.User, error) {
				return nil, store.ErrInvalidCredentials
			},
		}
		s := NewServer(fs, nil, "mock", "")
		body := jsonBody(t, loginRequest{Email: "seller@example.com", Password: "wrongpassword"})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
		rec := httptest.NewRecorder()
		s.handleLogin(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec); got.Error.Code != "invalid_credentials" {
			t.Errorf("code = %q", got.Error.Code)
		}
	})
}

func TestHandleMe(t *testing.T) {
	t.Run("logged in", func(t *testing.T) {
		fs := &fakeStore{
			getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
				if token != "tok123" {
					t.Errorf("token = %q", token)
				}
				return &auth.User{ID: fakeUserID, Email: "seller@example.com", DisplayName: "Nok", Role: auth.RoleUser}, nil
			},
		}
		s := NewServer(fs, nil, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tok123"})
		rec := httptest.NewRecorder()
		s.handleMe(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("no cookie", func(t *testing.T) {
		s := NewServer(&fakeStore{}, nil, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		rec := httptest.NewRecorder()
		s.handleMe(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec); got.Error.Code != "unauthorized" {
			t.Errorf("code = %q", got.Error.Code)
		}
	})
}

func TestHandleLogout(t *testing.T) {
	var deletedToken string
	fs := &fakeStore{
		deleteSessionFn: func(ctx context.Context, token string) error {
			deletedToken = token
			return nil
		},
	}
	s := NewServer(fs, nil, "mock", "")
	req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tok123"})
	rec := httptest.NewRecorder()
	s.handleLogout(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if deletedToken != "tok123" {
		t.Errorf("deleted token = %q, want tok123", deletedToken)
	}
	cookie := rec.Result().Cookies()[0]
	if cookie.MaxAge >= 0 {
		t.Errorf("expected logout to expire the cookie, MaxAge = %d", cookie.MaxAge)
	}
}
