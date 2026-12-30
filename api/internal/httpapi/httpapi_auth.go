package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/store"
)

const sessionCookieName = "session"

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

func toUserResponse(u *auth.User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Role: u.Role}
}

// ---- POST /api/auth/register ----

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed request body")
		return
	}

	email := auth.NormalizeEmail(req.Email)
	if !auth.ValidateEmail(email) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_email", "email is not a valid address")
		return
	}
	if !auth.ValidatePassword(req.Password) {
		writeError(w, http.StatusUnprocessableEntity, "weak_password",
			fmt.Sprintf("password must be at least %d characters, and %d bytes or fewer once UTF-8 encoded",
				auth.MinPasswordLength, auth.MaxPasswordBytes))
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if !auth.ValidateDisplayName(displayName) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "display name is required")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		log.Printf("httpapi: hash password: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not create account")
		return
	}

	role := auth.RoleUser
	if isAdminEmail(email) {
		role = auth.RoleAdmin
	}

	u, err := s.Store.CreateUser(r.Context(), email, hash, displayName, role)
	if err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			writeError(w, http.StatusUnprocessableEntity, "email_taken", "an account with this email already exists")
			return
		}
		log.Printf("httpapi: create user: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not create account")
		return
	}

	if err := s.startSession(w, r.Context(), u.ID); err != nil {
		log.Printf("httpapi: start session: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "account created, but could not start a session")
		return
	}

	writeJSON(w, http.StatusCreated, toUserResponse(u))
}

// ---- POST /api/auth/login ----

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed request body")
		return
	}

	u, err := s.Store.VerifyLogin(r.Context(), auth.NormalizeEmail(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, store.ErrInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "invalid_credentials", "incorrect email or password")
			return
		}
		log.Printf("httpapi: verify login: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not log in")
		return
	}

	if err := s.startSession(w, r.Context(), u.ID); err != nil {
		log.Printf("httpapi: start session: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not start a session")
		return
	}

	writeJSON(w, http.StatusOK, toUserResponse(u))
}

// ---- POST /api/auth/logout ----

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err := s.Store.DeleteSession(r.Context(), cookie.Value); err != nil {
			log.Printf("httpapi: delete session: %v", err)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]bool{})
}

// ---- GET /api/auth/me ----

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u, err := s.currentUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not logged in")
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(u))
}

// ---- helpers ----

func (s *Server) startSession(w http.ResponseWriter, ctx context.Context, userID string) error {
	token, expiresAt, err := s.Store.CreateSession(ctx, userID)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *Server) currentUser(r *http.Request) (*auth.User, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, store.ErrUnauthorized
	}
	return s.Store.GetSessionUser(r.Context(), cookie.Value)
}

// isAdminEmail checks email (already normalized) against the comma-separated ADMIN_EMAILS environment
// variable. This is a deliberately simple bootstrap: there is no invite-code or promotion flow yet.
func isAdminEmail(email string) bool {
	raw := os.Getenv("ADMIN_EMAILS")
	if raw == "" {
		return false
	}
	for _, e := range strings.Split(raw, ",") {
		if auth.NormalizeEmail(e) == email {
			return true
		}
	}
	return false
}
