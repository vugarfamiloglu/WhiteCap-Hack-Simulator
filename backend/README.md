# WhiteCap Backend

Go 1.22+ HTTP API for the WhiteCap ethical hacking simulator.

## Run locally

```bash
cp .env.example .env
go mod download
go run ./cmd/server
```

Listens on `http://localhost:7000`.

## Architecture

```
cmd/server/main.go
  ├── config.Load()
  ├── db.Open()          # SQLite + migrations
  ├── auth.New()         # JWT + bcrypt
  ├── api.NewServer()
  └── http.Server.ListenAndServe()

internal/
  api/                   # Gin handlers
  auth/                  # JWT + bcrypt
  config/                # env loader
  db/                    # SQLite + migrations
  models/                # User, LabProgress, Submission, Achievement
  labs/
    catalog.go           # All lab metadata (briefing, scenario, hints, write-up)
    validator.go         # Pure-Go validators per lab — the educational core
    theory.go            # Standalone theory articles
```

## Why pure-Go validators?

Every lab's "did you exploit it?" check is a regular function that pattern-matches the user's payload against a **model** of the vulnerability — no actual SQL is run, no XSS executes, no command runs on the host. This makes the platform:

- **Safe to run anywhere** — no malicious code is ever interpreted.
- **Educational** — the validator can explain *why* an answer worked or didn't.
- **Self-contained** — one binary, one SQLite file, no extra services.

The downside is that validators are conservative — there might be a creative payload that would exploit a real vulnerable system but doesn't match the pattern. That's OK: the goal is to teach the **idea**, not to test every variant. Hints push users toward the canonical answer.

## API

### Auth
- `POST /api/auth/register` — `{ email, username, password }`
- `POST /api/auth/login`    — `{ email, password }`
- `GET  /api/me`            — auth required

### Labs (auth required)
- `GET  /api/labs`                  — list with per-user status
- `GET  /api/labs/:id`              — full briefing (write-up hidden until solved)
- `POST /api/labs/:id/submit`       — `{ payload }`; returns `{ success, feedback, points_awarded, first_solve }`
- `POST /api/labs/:id/hint`         — reveal next hint (costs ~25% of points)

### Theory (public)
- `GET /api/theory`
- `GET /api/theory/:slug`

### Other
- `GET /api/dashboard`     — auth: stats + recent activity + suggested labs
- `GET /api/leaderboard`   — public
- `GET /api/achievements`  — auth: unlocked badges

## Adding a new lab

1. Append an entry to `Catalog` in `internal/labs/catalog.go`.
2. Add a `case "your-id":` branch to `Validate` in `internal/labs/validator.go`.
3. Implement the per-lab validator function. Return a feedback message that teaches.

That's it — no DB migration, no UI change.

## Build & test

```bash
go build -o whitecap ./cmd/server
go test ./...
```
