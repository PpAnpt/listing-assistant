# listing-assistant

Write a listing for a secondhand item from one photo, without claiming things the photo cannot show.

## The idea

A seller wants a quick title and description. An AI can draft them from a photo, but it can also state things it cannot know, such as "genuine" or "fully working". So:

- **The AI only proposes.** Each proposal is marked *visible* or *inferred*, with the evidence when there is one.
- **A person checks every item.** Accept, edit, reject or skip. Nothing is preselected.
- **No guessing what a photo cannot show.** Items such as working condition or age start as *unknown* for the seller to fill in.

The title and description are built only from what the seller accepted, edited or added.

## What is in v2

v1 turned one photo into a checked title and description. v2 builds a small secondhand marketplace on top of it:

- **Accounts:** register, log in and log out.
- **Selling:** publish a confirmed listing with a price in Thai baht, change the price, hide it or show it again. The photo is stored.
- **Marketplace:** anyone can search by keyword, filter by category, sort by newest or price, and open a listing.

There is no buying or reserving, and no admin page yet.

## How it works

The app opens on the **Marketplace**. The header has three tabs:

- **Marketplace:** search, filter and sort published listings. No account needed.
- **Sell:** the steps below. Switching tabs keeps an unfinished listing; reloading the page or logging out clears it.
- **Profile:** your display name and your confirmed listings, including hidden and unpublished ones, with price and visibility controls. Unfinished drafts are not shown. It asks you to log in first.

Anyone can use **Sell** without an account. To publish, **log in before uploading the photo**: a listing created while logged out cannot be published later.

In the Sell tab:

1. **Upload** one photo (JPEG, PNG or WebP, up to 5 MB).
2. **Review** each claim, then confirm.
3. **Copy** the title and the description.

These screenshots are from v1, before accounts, the marketplace and the header tabs.

![Upload: a photo of a phone is selected](docs/images/1-upload.png)

![Review: each claim shows its source and evidence, and the seller decides on each one](docs/images/2-review.png)

![Copy: the finished title and description](docs/images/3-copy.png)

## Architecture

```mermaid
flowchart LR
  B[Browser: React app] -->|/api, /healthz| V[Vite dev server proxy]
  V --> A[Go API]
  A --> D[(PostgreSQL)]
  A --> G[Gemini API or built-in mock]
```

- **Web:** React, TypeScript, Vite, plain CSS (`web/`)
- **API:** Go standard `net/http`, pgx (`api/`)
- **Data and AI:** PostgreSQL 17, Gemini API through the Go `genai` SDK
- **API contract:** [docs/api.md](docs/api.md) (in Thai)

## Run it

You need Git, Docker with Compose, and Node.js 22.12+ or 24. Go runs inside Docker.

### 1. Get the code and start the database

PowerShell:

```powershell
git clone https://github.com/PpAnpt/listing-assistant.git
cd listing-assistant
Copy-Item .env.example .env
docker compose up -d --wait
```

Mac/Linux:

```bash
git clone https://github.com/PpAnpt/listing-assistant.git
cd listing-assistant
cp .env.example .env
docker compose up -d --wait
```

### 2. Start the API

Run this from the repository root and leave it running. The first start downloads Go modules.

PowerShell:

```powershell
docker run --rm --init --name listing-assistant-api -p 8080:8080 --add-host=host.docker.internal:host-gateway -v "${PWD}:/src" -w /src/api -e PORT=8080 -e "DATABASE_URL=postgres://app:app@host.docker.internal:5433/listing?sslmode=disable" golang:1.27 go run .
```

Mac/Linux:

```bash
docker run --rm --init --name listing-assistant-api -p 8080:8080 --add-host=host.docker.internal:host-gateway -v "$PWD:/src" -w /src/api -e PORT=8080 -e "DATABASE_URL=postgres://app:app@host.docker.internal:5433/listing?sslmode=disable" golang:1.27 go run .
```

To stop it, run `docker stop listing-assistant-api` in another terminal.

### 3. Start the web app

In a second terminal, from the repository root (same commands on all systems):

```bash
cd web
npm ci
npm run dev
```

Open http://localhost:5173.

### Demo data

Optional, for local testing. With the database and API running, from `web/` (same on Windows and Mac):

```bash
npm run seed
```

| Account | Listings |
|---|---|
| `many@example.com` | 25 published |
| `few@example.com` | 3, one of them hidden |
| `empty@example.com` | none |

The password for all three is `demo-test-123`. Never use these accounts outside your own machine.

The ports come from `DB_PORT` in `.env` and `VITE_API_TARGET` in `web/.env.local` (defaults 5433 and 8080). To override them, set `SEED_DB_PORT` and `SEED_API_PORT`.

The command only connects to this machine, never calls Gemini (photos are generated placeholders), and can be run again without making duplicates. It does not delete listings or accounts, and it stops if one of these emails belongs to an account it did not create.

### Mock or Gemini

`.env.example` sets `AI_MODE=mock`: no key is needed, and every photo gets the same sample phone.

For real results, edit `.env`, then stop and start the API again:

```
AI_MODE=gemini
GEMINI_API_KEY=your key
GEMINI_MODEL=a Gemini model name
```

Never commit `.env`. In Gemini mode your photo is sent to Google's Gemini API.

### If a port is taken

- **Database (5433):** set `DB_PORT` in `.env`, and use the same port in `DATABASE_URL` in the API command.
- **API (8080):** change the first number in `-p 8080:8080`, and put `VITE_API_TARGET=http://localhost:<port>` in `web/.env.local`.

## Guardrails

The API applies these to the AI's answer before anyone sees it:

- The AI may only answer: item type, brand, model, color, material, defect, accessory.
- Working condition, age, authenticity, size, battery health and similar are added as *unknown*, depending on the category.
- A value containing `fully working`, `works properly`, `authentic`, `genuine`, `never repaired`, `no defects`, `like new` or `100%` is dropped.
- *Visible* without evidence becomes *inferred*.

On confirm, every claim needs a decision and the item type must have a value.

## Tests

From the repository root. API tests:

```powershell
docker run --rm -v "${PWD}:/src" -w /src/api golang:1.27 go test ./...
```

On Mac/Linux, use `"$PWD:/src"`.

### Database tests

The database tests are skipped unless `TEST_DATABASE_URL` is set. They write to that database, so give them their own. From the repository root, with `docker compose up -d --wait` done (PowerShell; on Mac/Linux use `"$PWD:/src"`):

```powershell
docker compose exec db createdb -U app listing_test
docker run --rm --add-host=host.docker.internal:host-gateway -v "${PWD}:/src" -w /src/api -e "TEST_DATABASE_URL=postgres://app:app@host.docker.internal:5433/listing_test?sslmode=disable" golang:1.27 go test -count=1 ./...
docker compose exec db dropdb -U app listing_test
```

If you changed `DB_PORT`, use that port instead of 5433.

Web tests, build and lint:

```bash
cd web
npm ci
npm test
npm run build
npm run lint
```

If Windows Application Control blocks the lint binary, run lint in Docker from the repository root (PowerShell):

```powershell
docker run --rm -v "${PWD}/web:/src:ro" node:24-alpine sh -c 'mkdir /tmp/web && cd /src && tar --exclude=./node_modules --exclude=./dist --exclude="*.local" -cf - . | tar -xf - -C /tmp/web && cd /tmp/web && npm ci && npm run lint'
```

### End-to-end test

The Playwright tests cover upload, review, confirm, copy and "List another item", and moving between the tabs: the login page, keeping a draft, publishing, logging out, and the header on a narrow phone. They start its own database, mock API and web server on ports 5440, 8090 and 5190, and remove them afterwards, so they never call Gemini. They need Docker.

```bash
cd web
npm run e2e
```

It uses the installed Microsoft Edge. To use another Chromium-based browser, set `E2E_CHANNEL`, for example on a Mac with Google Chrome:

```bash
E2E_CHANNEL=chrome npm run e2e
```

The v1 screenshots above were made with `npm run screenshots -- <path to a photo>`, run against a web app whose API is in Gemini mode. It sends the photo to Gemini.

## Limitations

- Runs locally only. Not deployed, and there is no CI.
- No buying, reserving or "sold" status, no payment, and no price suggestion.
- Buyers cannot contact a seller, and the marketplace shows nothing about who is selling.
- No admin page or reporting yet. An email listed in `ADMIN_EMAILS` (in `.env`) gets the `admin` role when it registers, but nothing uses the role so far. Emails are not verified.
- A confirmed listing's text cannot be edited, and a listing cannot be deleted. You can change the price or hide it.
- No password reset or login rate limit, and the session cookie is not marked `Secure`. Do not expose the app to the internet as it is.
- One photo per listing, up to 5 MB and 64 million pixels. A logged-out draft's photo is not stored. A logged-in one is stored in PostgreSQL, re-encoded as JPEG with EXIF/GPS removed.
- A listing created while logged out cannot be published, and anyone who has its ID can read it.
- Reloading the page or using the browser's Back button loses the listing in the Sell tab. Profile lists confirmed listings but cannot reopen their copy page, and unfinished drafts cannot be reopened.
- The AI can be wrong, and results differ between runs. The review step is the safeguard.
- The banned-phrase check is a plain text match on AI values. It does not check the evidence text or what the seller types, and it also drops honest wording such as "genuine leather".
- Copy buttons need `localhost` or HTTPS.
- The app is in English only.
- The web unit tests cover logic, not components; the end-to-end tests cover the main paths. The database tests cover only the hide/show rule.

## Who did what, and how AI was used

Based on the Git history and pull requests up to #34.

**v1**

- **asamapornch:** the backend: database, API endpoints, Gemini integration and guardrail rules (#14–#18), and bringing the stacked work into `main` (#27).
- **PpAnpt:** project setup and API contract (#12, #13), the web app, the database port setting and fixes to the AI output (#19–#23), the README, end-to-end test and screenshots (#24, #26).
- #12, #14–#24 and #26 were approved on GitHub by the other person. #13 and #27 have no GitHub review.

**v2**

- **asamapornch:** accounts (#29), selling with photo and price (#31), marketplace search and detail page (#33).
- **PpAnpt:** sign-in panel layout and demo data command (#33), header tabs and profile grid (#34), and the fixes requested in review on #31 and #33.
- #29, #31 and #33 were reviewed by Claude Code from PpAnpt's account. Claude Code also wrote the review fixes, so those had no independent review. #34 has only a Claude Code review, posted from its author's account.

**AI use**

- AI tools wrote much of the code, tests and documentation. Up to #34, 45 of the 46 non-merge commits carry a Claude co-author line. The line shows that Claude helped, not how much.
- People set the scope and priorities and decided what to merge.
- PpAnpt ran the test suites and tried the main flows in a browser.
- Separately, the app itself uses the Gemini API to draft claims from a photo.
