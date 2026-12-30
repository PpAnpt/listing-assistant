// Package store manages the PostgreSQL connection pool, migrations, and listing/claims queries
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/rules"
	"listing-assistant/api/migrations"
)

var (
	ErrNotFound         = errors.New("store: listing not found")
	ErrAlreadyConfirmed = errors.New("store: listing already confirmed")
)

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
	_, err := s.Pool.Exec(ctx, migrations.Init)
	if err != nil {
		return fmt.Errorf("store: migrate: %w", err)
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
