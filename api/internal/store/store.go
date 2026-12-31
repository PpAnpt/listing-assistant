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
	"listing-assistant/api/internal/market"
	"listing-assistant/api/internal/rules"
	"listing-assistant/api/migrations"
)

var (
	ErrNotFound         = errors.New("store: listing not found")
	ErrAlreadyConfirmed = errors.New("store: listing already confirmed")
	ErrForbidden        = errors.New("store: not the owner of this listing")
	ErrNotConfirmed     = errors.New("store: listing is not confirmed yet")
	ErrNotPublished     = errors.New("store: listing has not been published")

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
	for _, sql := range []string{migrations.Init, migrations.Users, migrations.SellListing} {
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

// NewListing is the input to CreateListing. OwnerID and PhotoData are nil for an anonymous
// (logged-out) draft, which is never persisted with a photo, matching v1's behavior.
type NewListing struct {
	Category  string
	AIMode    string
	ModelName *string
	LatencyMs *int
	Claims    []rules.Claim

	OwnerID          *string
	PhotoData        []byte
	PhotoContentType string
}

// CreateListing saves a new draft listing and all of its claims in a single transaction.
func (s *Store) CreateListing(ctx context.Context, in NewListing) (*listing.Listing, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var photoContentType *string
	if in.PhotoData != nil {
		photoContentType = &in.PhotoContentType
	}

	var id string
	err = tx.QueryRow(ctx,
		`INSERT INTO listings (status, ai_category, ai_mode, model_name, latency_ms, owner_id, photo_data, photo_content_type)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id`,
		listing.StatusReviewing, in.Category, in.AIMode, in.ModelName, in.LatencyMs, in.OwnerID, in.PhotoData, photoContentType,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("store: insert listing: %w", err)
	}

	result := &listing.Listing{
		ID:           id,
		Status:       listing.StatusReviewing,
		Category:     in.Category,
		AIMode:       in.AIMode,
		Title:        "",
		Description:  "",
		Claims:       make([]listing.Claim, 0, len(in.Claims)),
		OwnerID:      in.OwnerID,
		IsOwner:      in.OwnerID != nil,
		HasPhoto:     in.PhotoData != nil,
		MarketStatus: listing.MarketUnpublished,
	}

	for position, c := range in.Claims {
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

// GetListing reads a listing and its claims by id (claims ordered by position). IsOwner is not
// set here: the caller compares OwnerID against the current requester, since that's a per-request
// concern the store layer doesn't know about.
func (s *Store) GetListing(ctx context.Context, id string) (*listing.Listing, error) {
	var l listing.Listing
	var finalTitle, finalDescription string
	var hasPhoto bool
	err := s.Pool.QueryRow(ctx,
		`SELECT id, status, ai_category, ai_mode, final_title, final_description,
		        owner_id, price_baht, market_status, photo_data IS NOT NULL
		 FROM listings WHERE id = $1`,
		id,
	).Scan(&l.ID, &l.Status, &l.Category, &l.AIMode, &finalTitle, &finalDescription,
		&l.OwnerID, &l.PriceBaht, &l.MarketStatus, &hasPhoto)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store: get listing: %w", err)
	}
	l.HasPhoto = hasPhoto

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
// then validates and applies every claim's action (internal/listing.ResolveConfirm) before persisting the result.
// requesterID is nil for an anonymous caller; an owned listing (ownerID set) can only be confirmed by its
// owner, while an anonymous (ownerless) listing can be confirmed by anyone, matching v1's behavior.
func (s *Store) ConfirmListing(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction, requesterID *string) (title, description string, err error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", "", fmt.Errorf("store: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var status string
	var ownerID *string
	err = tx.QueryRow(ctx, `SELECT status, owner_id FROM listings WHERE id = $1 FOR UPDATE`, id).Scan(&status, &ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrNotFound
		}
		return "", "", fmt.Errorf("store: lock listing: %w", err)
	}
	if ownerID != nil && (requesterID == nil || *requesterID != *ownerID) {
		return "", "", ErrForbidden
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

// GetListingPhoto returns the stored photo for id, if any, plus enough to decide access
// (ownerID, marketStatus). It returns ErrNotFound both when the listing doesn't exist and when
// it has no stored photo (an anonymous draft never gets one).
func (s *Store) GetListingPhoto(ctx context.Context, id string) (data []byte, contentType string, ownerID *string, marketStatus string, err error) {
	var ct *string
	err = s.Pool.QueryRow(ctx,
		`SELECT photo_data, photo_content_type, owner_id, market_status FROM listings WHERE id = $1`,
		id,
	).Scan(&data, &ct, &ownerID, &marketStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", nil, "", ErrNotFound
		}
		return nil, "", nil, "", fmt.Errorf("store: get listing photo: %w", err)
	}
	if data == nil {
		return nil, "", nil, "", ErrNotFound
	}
	if ct != nil {
		contentType = *ct
	}
	return data, contentType, ownerID, marketStatus, nil
}

// PublishListing sets a listing's price and marks it published. The listing must be confirmed
// and owned by requesterID.
func (s *Store) PublishListing(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
	if err := s.requireOwnedAndConfirmed(ctx, id, requesterID); err != nil {
		return nil, err
	}
	_, err := s.Pool.Exec(ctx,
		`UPDATE listings SET price_baht = $1, market_status = $2, published_at = now() WHERE id = $3`,
		priceBaht, listing.MarketPublished, id,
	)
	if err != nil {
		return nil, fmt.Errorf("store: publish listing: %w", err)
	}
	return s.getOwnedListing(ctx, id, requesterID)
}

// SetListingPrice changes the price of a listing the caller owns, without touching its market status.
func (s *Store) SetListingPrice(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
	if err := s.requireOwnedAndConfirmed(ctx, id, requesterID); err != nil {
		return nil, err
	}
	_, err := s.Pool.Exec(ctx, `UPDATE listings SET price_baht = $1 WHERE id = $2`, priceBaht, id)
	if err != nil {
		return nil, fmt.Errorf("store: set listing price: %w", err)
	}
	return s.getOwnedListing(ctx, id, requesterID)
}

// SetListingMarketStatus moves a listing between "published" and "hidden". It is a no-op
// (but not an error) if the listing is already in the requested status. It returns
// ErrNotPublished if the listing was never published, or would be shown without a price.
func (s *Store) SetListingMarketStatus(ctx context.Context, id, requesterID, newStatus string) (*listing.Listing, error) {
	if err := s.requireOwnedAndConfirmed(ctx, id, requesterID); err != nil {
		return nil, err
	}
	var current string
	var priceBaht *int
	if err := s.Pool.QueryRow(ctx, `SELECT market_status, price_baht FROM listings WHERE id = $1`, id).
		Scan(&current, &priceBaht); err != nil {
		return nil, fmt.Errorf("store: load market status: %w", err)
	}
	// Nothing moves a listing back to unpublished or clears its price, so this check cannot go
	// stale before the update.
	allowed := listing.CanHide(current)
	if newStatus == listing.MarketPublished {
		allowed = listing.CanShow(current, priceBaht)
	}
	if !allowed {
		return nil, ErrNotPublished
	}
	_, err := s.Pool.Exec(ctx, `UPDATE listings SET market_status = $1 WHERE id = $2`, newStatus, id)
	if err != nil {
		return nil, fmt.Errorf("store: set listing market status: %w", err)
	}
	return s.getOwnedListing(ctx, id, requesterID)
}

// requireOwnedAndConfirmed returns ErrNotFound/ErrForbidden/ErrNotConfirmed as appropriate before
// any of the owner-only mutations above touch the row.
func (s *Store) requireOwnedAndConfirmed(ctx context.Context, id, requesterID string) error {
	var status string
	var ownerID *string
	err := s.Pool.QueryRow(ctx, `SELECT status, owner_id FROM listings WHERE id = $1`, id).Scan(&status, &ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("store: load listing: %w", err)
	}
	if ownerID == nil || *ownerID != requesterID {
		return ErrNotFound
	}
	if status != listing.StatusConfirmed {
		return ErrNotConfirmed
	}
	return nil
}

// getOwnedListing re-reads a listing already known to belong to requesterID, for returning the
// fresh state after a mutation.
func (s *Store) getOwnedListing(ctx context.Context, id, requesterID string) (*listing.Listing, error) {
	l, err := s.GetListing(ctx, id)
	if err != nil {
		return nil, err
	}
	l.IsOwner = l.OwnerID != nil && *l.OwnerID == requesterID
	return l, nil
}

// ListOwnerListings returns confirmed listings owned by ownerID (newest first), for the
// "My listings" page. Claims are never loaded for this summary view.
func (s *Store) ListOwnerListings(ctx context.Context, ownerID string) ([]listing.Listing, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT id, status, ai_category, ai_mode, final_title, final_description,
		        price_baht, market_status, photo_data IS NOT NULL
		 FROM listings
		 WHERE owner_id = $1 AND status = $2
		 ORDER BY confirmed_at DESC`,
		ownerID, listing.StatusConfirmed,
	)
	if err != nil {
		return nil, fmt.Errorf("store: list owner listings: %w", err)
	}
	defer rows.Close()

	out := make([]listing.Listing, 0)
	for rows.Next() {
		var l listing.Listing
		if err := rows.Scan(&l.ID, &l.Status, &l.Category, &l.AIMode, &l.Title, &l.Description,
			&l.PriceBaht, &l.MarketStatus, &l.HasPhoto); err != nil {
			return nil, fmt.Errorf("store: scan owner listing: %w", err)
		}
		l.IsOwner = true
		l.Claims = make([]listing.Claim, 0)
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: read owner listings: %w", err)
	}
	return out, nil
}

// ListMarketListings searches published, not-hidden listings for the public marketplace.
// keyword and category are always sent as query parameters (never concatenated into SQL),
// matched with "" treated as "no filter". sortOrder picks between two hardcoded ORDER BY
// clauses in Go -- a placeholder can't parameterize a column/direction, so this two-way
// switch (never the raw, attacker-influenced query string) is what keeps it injection-safe.
func (s *Store) ListMarketListings(ctx context.Context, keyword, category string, sortOrder market.Sort, page int) (results []listing.Listing, total int, err error) {
	var likePattern *string
	if keyword != "" {
		p := market.LikePattern(keyword)
		likePattern = &p
	}
	var categoryFilter *string
	if category != "" {
		categoryFilter = &category
	}

	const where = `status = $1 AND market_status = $2
		AND ($3::text IS NULL OR final_title ILIKE $3 ESCAPE '\' OR final_description ILIKE $3 ESCAPE '\')
		AND ($4::text IS NULL OR ai_category = $4)`

	err = s.Pool.QueryRow(ctx, `SELECT count(*) FROM listings WHERE `+where,
		listing.StatusConfirmed, listing.MarketPublished, likePattern, categoryFilter,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("store: count market listings: %w", err)
	}

	orderBy := "confirmed_at DESC"
	if sortOrder == market.SortPrice {
		orderBy = "price_baht ASC NULLS LAST"
	}

	rows, err := s.Pool.Query(ctx,
		`SELECT id, final_title, final_description, ai_category, price_baht, photo_data IS NOT NULL
		 FROM listings WHERE `+where+`
		 ORDER BY `+orderBy+`
		 LIMIT $5 OFFSET $6`,
		listing.StatusConfirmed, listing.MarketPublished, likePattern, categoryFilter,
		market.PageSize, (page-1)*market.PageSize,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("store: list market listings: %w", err)
	}
	defer rows.Close()

	results = make([]listing.Listing, 0)
	for rows.Next() {
		var l listing.Listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Category, &l.PriceBaht, &l.HasPhoto); err != nil {
			return nil, 0, fmt.Errorf("store: scan market listing: %w", err)
		}
		l.Status = listing.StatusConfirmed
		l.MarketStatus = listing.MarketPublished
		l.Claims = make([]listing.Claim, 0)
		results = append(results, l)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store: read market listings: %w", err)
	}
	return results, total, nil
}
