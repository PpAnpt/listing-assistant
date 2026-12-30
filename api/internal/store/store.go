// Package store manages the PostgreSQL connection pool, migrations, and listing/claims queries
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/rules"
	"listing-assistant/api/migrations"
)

var (
	ErrNotFound         = errors.New("store: listing not found")
	ErrAlreadyConfirmed = errors.New("store: listing already confirmed")

	ErrEmailTaken         = errors.New("store: email already registered")
	ErrInvalidCredentials = errors.New("store: invalid email or password")
	ErrUnauthorized       = errors.New("store: no valid session")
)

// sessionTTL is how long a session stays valid after it's created
const sessionTTL = 7 * 24 * time.Hour

type Store struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("store: create pool: %w", err)
	}
	return &Store{Pool: pool}, nil
}

func (s *Store) Migrate(ctx context.Context) error {
	for _, sql := range []string{migrations.Init, migrations.Users} {
		if _, err := s.Pool.Exec(ctx, sql); err != nil {
			return fmt.Errorf("store: migrate: %w", err)
		}
	}
	return nil
}

// Ping checks whether the database is still reachable, for /healthz
func (s *Store) Ping(ctx context.Context) error {
	return s.Pool.Ping(ctx)
}

func (s *Store) Close() {
	s.Pool.Close()
}

// CreateListing saves a new draft listing and all of its claims in a single transaction. No image is ever persisted.
func (s *Store) CreateListing(ctx context.Context, category, aiMode string, modelName *string, latencyMs *int, claims []rules.Claim) (*listing.Listing, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var id string
	err = tx.QueryRow(ctx,
		`INSERT INTO listings (status, ai_category, ai_mode, model_name, latency_ms)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		listing.StatusReviewing, category, aiMode, modelName, latencyMs,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("store: insert listing: %w", err)
	}

	result := &listing.Listing{
		ID:          id,
		Status:      listing.StatusReviewing,
		Category:    category,
		AIMode:      aiMode,
		Title:       "",
		Description: "",
		Claims:      make([]listing.Claim, 0, len(claims)),
	}

	for position, c := range claims {
		var claimID string
		err = tx.QueryRow(ctx,
			`INSERT INTO claims (listing_id, position, field, value, source, evidence, review_status)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id`,
			id, position, c.Field, c.Value, c.Source, c.Evidence, listing.ReviewPending,
		).Scan(&claimID)
		if err != nil {
			return nil, fmt.Errorf("store: insert claim: %w", err)
		}

		result.Claims = append(result.Claims, listing.Claim{
			ID:           claimID,
			Field:        c.Field,
			Value:        c.Value,
			Source:       c.Source,
			Evidence:     c.Evidence,
			FinalValue:   nil,
			ReviewStatus: listing.ReviewPending,
		})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("store: commit tx: %w", err)
	}
	return result, nil
}

// GetListing reads a listing and its claims by id (claims ordered by position)
func (s *Store) GetListing(ctx context.Context, id string) (*listing.Listing, error) {
	var l listing.Listing
	var finalTitle, finalDescription string
	err := s.Pool.QueryRow(ctx,
		`SELECT id, status, ai_category, ai_mode, final_title, final_description
		 FROM listings WHERE id = $1`,
		id,
	).Scan(&l.ID, &l.Status, &l.Category, &l.AIMode, &finalTitle, &finalDescription)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store: get listing: %w", err)
	}

	if l.Status == listing.StatusConfirmed {
		l.Title = finalTitle
		l.Description = finalDescription
	}

	rows, err := s.Pool.Query(ctx,
		`SELECT id, field, value, source, evidence, final_value, review_status
		 FROM claims WHERE listing_id = $1 ORDER BY position`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("store: get claims: %w", err)
	}
	defer rows.Close()

	l.Claims = make([]listing.Claim, 0)
	for rows.Next() {
		var c listing.Claim
		if err := rows.Scan(&c.ID, &c.Field, &c.Value, &c.Source, &c.Evidence, &c.FinalValue, &c.ReviewStatus); err != nil {
			return nil, fmt.Errorf("store: scan claim: %w", err)
		}
		l.Claims = append(l.Claims, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: read claims: %w", err)
	}

	return &l, nil
}

// ConfirmListing locks the listing row with SELECT ... FOR UPDATE to prevent two concurrent confirm requests,
// then validates and applies every claim's action (internal/listing.ResolveConfirm) before persisting the result
func (s *Store) ConfirmListing(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction) (title, description string, err error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", "", fmt.Errorf("store: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM listings WHERE id = $1 FOR UPDATE`, id).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrNotFound
		}
		return "", "", fmt.Errorf("store: lock listing: %w", err)
	}
	if status == listing.StatusConfirmed {
		return "", "", ErrAlreadyConfirmed
	}

	rows, err := tx.Query(ctx,
		`SELECT id, field, value, source, evidence FROM claims WHERE listing_id = $1 ORDER BY position`,
		id,
	)
	if err != nil {
		return "", "", fmt.Errorf("store: get claims: %w", err)
	}
	var claims []listing.Claim
	for rows.Next() {
		var c listing.Claim
		if err := rows.Scan(&c.ID, &c.Field, &c.Value, &c.Source, &c.Evidence); err != nil {
			rows.Close()
			return "", "", fmt.Errorf("store: scan claim: %w", err)
		}
		claims = append(claims, c)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return "", "", fmt.Errorf("store: read claims: %w", rowsErr)
	}

	resolved, err := listing.ResolveConfirm(claims, actions)
	if err != nil {
		return "", "", err
	}

	title = listing.BuildTitle(resolved)
	description = listing.BuildDescription(resolved)

	fieldsEdited := 0
	for _, c := range resolved {
		if c.ReviewStatus == listing.ReviewEdited || c.ReviewStatus == listing.ReviewProvided {
			fieldsEdited++
		}
	}

	for _, c := range resolved {
		_, err = tx.Exec(ctx,
			`UPDATE claims SET source = $1, final_value = $2, review_status = $3 WHERE id = $4`,
			c.Source, c.FinalValue, c.ReviewStatus, c.ID,
		)
		if err != nil {
			return "", "", fmt.Errorf("store: update claim: %w", err)
		}
	}

	_, err = tx.Exec(ctx,
		`UPDATE listings
		 SET status = $1, final_title = $2, final_description = $3, seconds_spent = $4, fields_edited = $5, confirmed_at = now()
		 WHERE id = $6`,
		listing.StatusConfirmed, title, description, secondsSpent, fieldsEdited, id,
	)
	if err != nil {
		return "", "", fmt.Errorf("store: update listing: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", "", fmt.Errorf("store: commit tx: %w", err)
	}
	return title, description, nil
}

// CreateUser inserts a new account with an already-hashed password. It returns ErrEmailTaken if the email is in use.
func (s *Store) CreateUser(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error) {
	var u auth.User
	err := s.Pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name, role)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, email, display_name, role`,
		email, passwordHash, displayName, role,
	).Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("store: create user: %w", err)
	}
	return &u, nil
}

// VerifyLogin checks email and password against the stored hash. It returns ErrInvalidCredentials for either
// an unknown email or a wrong password, without distinguishing between the two to the caller.
func (s *Store) VerifyLogin(ctx context.Context, email, password string) (*auth.User, error) {
	var u auth.User
	var passwordHash string
	err := s.Pool.QueryRow(ctx,
		`SELECT id, email, password_hash, display_name, role FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &passwordHash, &u.DisplayName, &u.Role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("store: verify login: %w", err)
	}
	if !auth.VerifyPassword(passwordHash, password) {
		return nil, ErrInvalidCredentials
	}
	return &u, nil
}

// CreateSession starts a new session for userID and returns its token and expiry
func (s *Store) CreateSession(ctx context.Context, userID string) (token string, expiresAt time.Time, err error) {
	token, err = auth.GenerateSessionToken()
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt = time.Now().Add(sessionTTL)
	_, err = s.Pool.Exec(ctx,
		`INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`,
		token, userID, expiresAt,
	)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("store: create session: %w", err)
	}
	return token, expiresAt, nil
}

// GetSessionUser looks up the user for a still-valid session token. It returns ErrUnauthorized if the token
// is unknown, expired, or has been deleted.
func (s *Store) GetSessionUser(ctx context.Context, token string) (*auth.User, error) {
	var u auth.User
	err := s.Pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.display_name, u.role
		 FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token = $1 AND s.expires_at > now()`,
		token,
	).Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, fmt.Errorf("store: get session user: %w", err)
	}
	return &u, nil
}

// DeleteSession removes a session (used on logout). Deleting an unknown token is not an error.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM sessions WHERE token = $1`, token)
	if err != nil {
		return fmt.Errorf("store: delete session: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
