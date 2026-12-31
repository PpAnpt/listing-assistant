// Command seed adds demo accounts and listings to a local development database. It never calls
// an AI, never deletes listings or accounts, and can be run again without making duplicates.
// Run it with `npm run seed` from web/.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/photo"
	"listing-assistant/api/internal/rules"
	"listing-assistant/api/internal/store"
)

func main() {
	log.SetFlags(0)
	if err := run(context.Background(), os.Getenv("DATABASE_URL"), os.Getenv("SEED_API_URL")); err != nil {
		log.Fatalf("seed: %v", err)
	}
}

func run(ctx context.Context, databaseURL, apiURL string) error {
	// Both checks come before any connection is made.
	if err := checkLocalDatabase(databaseURL); err != nil {
		return err
	}
	if err := checkLocalAPI(apiURL); err != nil {
		return err
	}
	if err := checkHealth(apiURL); err != nil {
		return err
	}

	db, err := store.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	// The API creates the tables. Another project's database is left alone.
	if _, err := db.Pool.Exec(ctx, `SELECT l.owner_id, l.market_status, c.listing_id, u.password_hash, s.token
		FROM listings l, claims c, users u, sessions s LIMIT 0`); err != nil {
		return fmt.Errorf("cannot use this database as a listing-assistant one (check the port, and start the API once): %w", err)
	}

	// Look at every account before writing anything, so a clash leaves the database untouched.
	ids := make([]string, len(accounts))
	for i, a := range accounts {
		if ids[i], err = findAccount(ctx, db, a); err != nil {
			return err
		}
	}

	photoNumber := 0
	for i, a := range accounts {
		if ids[i] == "" {
			hash, err := auth.HashPassword(demoPassword)
			if err != nil {
				return err
			}
			user, err := db.CreateUser(ctx, a.email, hash, a.displayName, auth.RoleUser)
			if err != nil {
				return err
			}
			ids[i] = user.ID
		}

		existing, err := db.ListOwnerListings(ctx, ids[i])
		if err != nil {
			return err
		}
		byTitle := make(map[string]listing.Listing, len(existing))
		for _, l := range existing {
			byTitle[l.Title] = l
		}

		created := 0
		for _, it := range a.items {
			photoNumber++
			l, found := byTitle[it.title()]
			if !found {
				id, err := createListing(ctx, db, ids[i], it, photoNumber)
				if err != nil {
					return fmt.Errorf("%s: %q: %w", a.email, it.title(), err)
				}
				l = listing.Listing{ID: id, MarketStatus: listing.MarketUnpublished}
				created++
			}
			// A listing that is already published or hidden is left as it is.
			if l.MarketStatus != listing.MarketUnpublished {
				continue
			}
			if _, err := db.PublishListing(ctx, l.ID, ids[i], it.price); err != nil {
				return err
			}
			if it.hidden {
				if _, err := db.SetListingMarketStatus(ctx, l.ID, ids[i], listing.MarketHidden); err != nil {
					return err
				}
			}
		}
		log.Printf("%s: %d listings added, %d already there", a.email, created, len(a.items)-created)
	}

	return verifyThroughAPI(apiURL)
}

// findAccount returns the id of a demo account made earlier, "" if there is none, and an error if
// the email belongs to an account this command did not create.
func findAccount(ctx context.Context, db *store.Store, a account) (string, error) {
	var id, hash, displayName string
	err := db.Pool.QueryRow(ctx, `SELECT id, password_hash, display_name FROM users WHERE email = $1`, a.email).
		Scan(&id, &hash, &displayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if displayName != a.displayName || !auth.VerifyPassword(hash, demoPassword) {
		return "", fmt.Errorf("%s already exists and is not a demo account, so nothing was changed", a.email)
	}
	return id, nil
}

// title is the title this item gets when confirmed
func (it item) title() string {
	return it.itemType + " " + it.brand + " " + it.model + " " + it.color
}

// createListing saves a draft with a placeholder photo and confirms it, accepting every value
func createListing(ctx context.Context, db *store.Store, ownerID string, it item, n int) (string, error) {
	picture, err := placeholderPNG(n)
	if err != nil {
		return "", err
	}
	jpegData, err := photo.Process(picture, "image/png")
	if err != nil {
		return "", err
	}
	category, claims := rules.Apply(it.category, it.claims())
	draft, err := db.CreateListing(ctx, store.NewListing{
		Category:         category,
		AIMode:           "mock",
		Claims:           claims,
		OwnerID:          &ownerID,
		PhotoData:        jpegData,
		PhotoContentType: photo.OutputContentType,
	})
	if err != nil {
		return "", err
	}
	if _, _, err := db.ConfirmListing(ctx, draft.ID, 0, confirmActions(draft.Claims), &ownerID); err != nil {
		return "", err
	}
	return draft.ID, nil
}

// confirmActions accepts every claim that has a value and skips the unknown ones
func confirmActions(claims []listing.Claim) []listing.ConfirmAction {
	actions := make([]listing.ConfirmAction, len(claims))
	for i, c := range claims {
		action := listing.ActionSkip
		if c.Value != nil {
			action = listing.ActionAccept
		}
		actions[i] = listing.ConfirmAction{ID: c.ID, Action: action}
	}
	return actions
}

// newClient never uses a proxy or follows a redirect, so requests stay on this machine
func newClient() *http.Client {
	jar, _ := cookiejar.New(nil) // cookiejar.New never fails without options
	return &http.Client{
		Jar:           jar,
		Timeout:       10 * time.Second,
		Transport:     &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func call(client *http.Client, method, url string, body, out any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s answered %s", method, url, res.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func checkHealth(apiURL string) error {
	var health struct {
		Status string `json:"status"`
	}
	if err := call(newClient(), http.MethodGet, apiURL+"/healthz", nil, &health); err != nil {
		return fmt.Errorf("the API is not reachable (is it running, and is the port right?): %w", err)
	}
	if health.Status != "ok" {
		return fmt.Errorf("the API is not healthy (status %q)", health.Status)
	}
	return nil
}

// verifyThroughAPI logs in as each demo account, which also proves the API reads the database
// that was just seeded
func verifyThroughAPI(apiURL string) error {
	for _, a := range accounts {
		client := newClient()
		login := map[string]string{"email": a.email, "password": demoPassword}
		if err := call(client, http.MethodPost, apiURL+"/api/auth/login", login, nil); err != nil {
			return fmt.Errorf("the API cannot log in %s, so it may use a different database: %w", a.email, err)
		}
		var mine struct {
			Listings []listing.Listing `json:"listings"`
		}
		if err := call(client, http.MethodGet, apiURL+"/api/me/listings", nil, &mine); err != nil {
			return err
		}
		// Ends the session this check started.
		if err := call(client, http.MethodPost, apiURL+"/api/auth/logout", nil, nil); err != nil {
			return err
		}
		log.Printf("API: %s has %d listings", a.email, len(mine.Listings))
	}
	log.Printf("Done. Password for all demo accounts: %s", demoPassword)
	return nil
}
