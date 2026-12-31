# listing-assistant

Write a listing for a secondhand item from one photo, without claiming things the photo cannot show.

## The idea

A seller wants a quick title and description. An AI can draft them from a photo, but it can also state things it cannot know, such as "genuine" or "fully working". So:

- **The AI only proposes.** Each proposal is marked *visible* or *inferred*, with the evidence when there is one.
- **A person checks every item.** Accept, edit, reject or skip. Nothing is preselected.
- **No guessing what a photo cannot show.** Items such as working condition or age start as *unknown* for the seller to fill in.

The title and description are built only from what the seller accepted, edited or added.

## How it works

The app opens on the **Marketplace**. The header has three tabs:

- **Marketplace:** search, filter and sort published listings. No account needed.
- **Sell:** the steps below. Switching tabs keeps an unfinished listing; reloading the page does not.
- **Profile:** your display name and all your listings, including hidden and unpublished ones, with price and visibility controls. It asks you to log in first.

Anyone can use **Sell** without an account. To publish, **log in before uploading the photo**: a listing created while logged out cannot be published later.

In the Sell tab:

1. **Upload** one photo (JPEG, PNG or WebP, up to 5 MB).
2. **Review** each claim, then confirm.
3. **Copy** the title and the description.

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

The database tests are skipped unless `TEST_DATABASE_URL` is set. Use a throwaway database, for example by adding `--add-host=host.docker.internal:host-gateway -e "TEST_DATABASE_URL=postgres://..."` to the command above.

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

The Playwright tests cover upload, review, confirm, copy and "List another item", and moving between the tabs: the login page, keeping a draft, publishing, and the header on a narrow phone. It starts its own database, mock API and web server on ports 5440, 8090 and 5190, and removes them afterwards, so it never calls Gemini. It needs Docker.

```bash
cd web
npm run e2e
```

It uses the installed Microsoft Edge. To use another Chromium-based browser, set `E2E_CHANNEL`, for example on a Mac with Google Chrome:

```bash
E2E_CHANNEL=chrome npm run e2e
```

The screenshots above come from `npm run screenshots -- <path to a photo>`, run against a web app whose API is in Gemini mode. It sends the photo to Gemini.

## Limitations

- Runs locally only. Not deployed, and there is no CI.
- No payment or price suggestion.
- One photo per listing. For an anonymous (logged-out) draft, the photo is not stored, same as before. For a listing created while logged in, the photo is stored (stripped of EXIF/GPS, orientation corrected, re-encoded as JPEG) so it can be shown once published.
- Selling (setting a price and publishing) requires an account; see [docs/api.md](docs/api.md) for the ownership and publish rules.
- The public marketplace (`GET /api/market`, no login needed) only lists published, not-hidden listings: keyword search over title/description, a category filter, newest/price sort, 20 per page.
- The AI can be wrong, and results differ between runs. The review step is the safeguard.
- The banned-phrase check is a plain text match on AI values. It does not check the evidence text or what the seller types, and it also drops honest wording such as "genuine leather".
- Reloading the page or using the browser's Back button loses the listing on screen. There is no page to reopen saved listings.
- Copy buttons need `localhost` or HTTPS.
- The app is in English only.
- The web unit tests cover logic, not components; the end-to-end tests cover the main paths. The database layer has no unit tests.

## Who did what

Based on the Git history and pull requests:

- **[asamapornch](https://github.com/asamapornch):** the backend: database, API endpoints, Gemini integration and guardrail rules (#14–#18).
- **[PpAnpt](https://github.com/PpAnpt):** project setup and API contract (#12, #13), the web app, the database port setting, and fixes to the AI output (#19–#23).
- **Reviews on GitHub:** PpAnpt reviewed #14–#18, and asamapornch reviewed #12.

Claude Code was used to help write the code; people set the tasks, tested the results and decided what to merge.
