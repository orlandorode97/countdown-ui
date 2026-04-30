# AGENTS.md

## Build & Run

```bash
go build -o countdown-tui .
./countdown-tui
```

No test suite exists. No linter or formatter config present.

## Module vs Directory

- Go module name: `countdown-tui` (see `go.mod:1`)
- Directory on disk: `/Users/orlandoromo/countdown`
- Import paths use `countdown-tui/internal/...`

## Authentication

Requires `credentials.json` in project root (gitignored). Get it from Google Cloud Console:

- OAuth 2.0 credential → Desktop app type
- Calendar API must be enabled in the project

Tokens persist to `~/.config/countdown-tui/token.json`. Delete that file to re-auth.

## Architecture

- **Entry**: `main.go` → sets up Bubble Tea v2 program with `ui.Model`
- **Auth**: `internal/auth/` — Google device authorization flow (not browser redirect)
- **Calendar**: `internal/calendar/` — fetches from primary calendar only, skips all-day and >24h events
- **UI**: `internal/ui/` — Bubble Tea v2 TUI (model/update/view + bigtext rendering)

## Debug Artifacts

- Auth module writes `[DEBUG]` lines to stderr
- Calendar module appends to `/tmp/countdown-calendar-debug.log`

## Duplicated Token Store

Two token store implementations exist:

- `internal/config/config.go` — clean version used by `main.go`
- `internal/auth/auth.go` — has its own `TokenStore` with debug logging

The auth version is used during token refresh; config version is used at startup.
