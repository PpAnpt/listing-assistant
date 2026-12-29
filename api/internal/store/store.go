// Package store จัดการ connection pool ของ PostgreSQL, migration, และ query ของ listing/claims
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

var ErrNotFound = errors.New("store: listing not found")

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

// Ping ใช้เช็กว่าฐานข้อมูลยังเชื่อมต่อได้ สำหรับ /healthz
func (s *Store) Ping(ctx context.Context) error {
	return s.Pool.Ping(ctx)
}

func (s *Store) Close() {
	s.Pool.Close()
}

// CreateListing บันทึก listing ร่างใหม่ + claims ทั้งหมดในธุรกรรมเดียว ไม่เก็บรูป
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

// GetListing อ่าน listing + claims ตาม id (เรียง claims ตาม position)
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
