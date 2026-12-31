package main

import (
	"testing"

	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/photo"
	"listing-assistant/api/internal/rules"
)

func TestCheckLocalDatabase(t *testing.T) {
	// Keeps the PG* variables of the machine running the test out of the result.
	t.Setenv("PGHOST", "")
	for url, wantOK := range map[string]bool{
		"postgres://app:app@localhost:5435/listing?sslmode=disable":            true,
		"postgres://app:app@127.0.0.1:5433/listing":                            true,
		"postgres://app:app@host.docker.internal:5435/listing":                 true,
		"postgres://app:app@db.example.com:5432/listing":                       false,
		"postgres://app:app@localhost:5433/listing?host=db.example.com":        false,
		"postgres://app:app@localhost:5433,db.example.com:5432/listing":        false,
		"host=db.example.com user=app password=app dbname=listing port=5432":   false,
		"postgres://app:app@localhost.example.com:5432/listing?sslmode=prefer": false,
	} {
		if err := checkLocalDatabase(url); (err == nil) != wantOK {
			t.Errorf("checkLocalDatabase(%q) = %v, want ok=%v", url, err, wantOK)
		}
	}
}

func TestCheckLocalAPI(t *testing.T) {
	for url, wantOK := range map[string]bool{
		"http://localhost:8082":            true,
		"http://host.docker.internal:8080": true,
		"http://example.com:8080":          false,
		"https://localhost:8080":           false,
		"http://localhost@example.com":     false,
		"":                                 false,
	} {
		if err := checkLocalAPI(url); (err == nil) != wantOK {
			t.Errorf("checkLocalAPI(%q) = %v, want ok=%v", url, err, wantOK)
		}
	}
}

func TestDemoData(t *testing.T) {
	want := map[string]struct{ total, hidden int }{
		"many@example.com":  {25, 0},
		"few@example.com":   {3, 1},
		"empty@example.com": {0, 0},
	}
	if len(accounts) != len(want) {
		t.Fatalf("got %d accounts, want %d", len(accounts), len(want))
	}
	categories := map[string]bool{}
	for _, a := range accounts {
		titles := map[string]bool{}
		hidden := 0
		for _, it := range a.items {
			if it.hidden {
				hidden++
			}
			if titles[it.title()] {
				t.Errorf("%s: duplicate title %q", a.email, it.title())
			}
			titles[it.title()] = true
			if !listing.ValidatePriceBaht(it.price) {
				t.Errorf("%q: invalid price %d", it.title(), it.price)
			}

			// The title the API builds must be the one a second run looks for, and no line may
			// be dropped by the rules.
			category, claims := rules.Apply(it.category, it.claims())
			categories[category] = true
			confirmed := make([]listing.Claim, len(claims))
			values := 0
			for i, c := range claims {
				confirmed[i] = listing.Claim{ID: string(rune('a' + i)), Field: c.Field, Value: c.Value}
				if c.Value != nil {
					values++
				}
			}
			if values != 5 {
				t.Errorf("%q: %d values survived the rules, want 5", it.title(), values)
			}
			resolved, err := listing.ResolveConfirm(confirmed, confirmActions(confirmed))
			if err != nil {
				t.Fatalf("%q: %v", it.title(), err)
			}
			if got := listing.BuildTitle(resolved); got != it.title() {
				t.Errorf("title = %q, want %q", got, it.title())
			}
		}
		if len(a.items) != want[a.email].total || hidden != want[a.email].hidden {
			t.Errorf("%s: %d listings, %d hidden", a.email, len(a.items), hidden)
		}
	}
	if len(categories) != 6 {
		t.Errorf("got categories %v, want all six", categories)
	}
}

func TestPlaceholderPhotoCanBeStored(t *testing.T) {
	picture, err := placeholderPNG(3)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := photo.Process(picture, "image/png"); err != nil {
		t.Fatal(err)
	}
}
