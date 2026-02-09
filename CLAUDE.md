# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go CLI (`ccli`) for Atlassian Confluence Server/Data Center. Single binary, zero external dependencies (stdlib only), targets Go 1.25.

## Build and Development Commands

```bash
make build              # Build for current platform → build/ccli
make test               # Run all tests with race detection
make test-short         # Run short tests only
make lint               # Run golangci-lint (v2.4.0, auto-installs)
make ci                 # Full CI pipeline: clean, mod, fmt, vet, lint, test, build
make coverage           # Generate coverage report → coverage.html
make build-all          # Build for Linux/macOS/Windows (amd64+arm64)
```

Run a single test:
```bash
go test -v -run TestListPages ./internal/api/
go test -v -run TestGetPage ./internal/api/
```

## Architecture

### Three-Layer Pattern

```
CLI (cmd/ccli/main.go)  →  API Layer (internal/api/)  →  HTTP Client (internal/client/)
```

- **`cmd/ccli/main.go`**: Entry point with manual two-level subcommand dispatch (`ccli page list`, `ccli space get`). Each `run*` function creates its own `flag.FlagSet` — no CLI framework used.
- **`internal/api/`**: Typed API service structs (`PageService`, `SpaceService`, `SearchService`) that build query params, call client, and decode JSON. Uses generic `PaginatedResponse[T]` for list endpoints. All Confluence REST types live in `types.go`. CQL query builder in `cql.go` (pure function, no HTTP coupling).
- **`internal/client/`**: Shared HTTP client with Bearer auth, retry with exponential backoff on 429/5xx (1s→2s→4s, capped at 10s), 10MB response size limit.
- **`internal/client/errors.go`**: `APIError` struct with sentinel checks: `IsNotFound()`, `IsAuthError()`, `IsRateLimited()`. Error messages match specific HTTP status codes (401→"Authentication failed", 403→"Permission denied", etc.).
- **`internal/config/`**: Loads `.env` file (CWD) → environment variables → error if required fields missing. Env vars take priority over `.env` values.
- **`internal/format/`**: `Formatter` interface with `TableFormatter` (tabwriter) and `JSONFormatter` implementations. Adding a new output type requires implementing the `Formatter` interface.
- **`internal/banner/`**: Version banner display.

### Key Design Decisions

- **Stdlib only** — `net/http`, `encoding/json`, `text/tabwriter`, `flag`, `log/slog`. No external deps.
- **Bearer token auth** — `Authorization: Bearer <PAT>` header on every request.
- **Table default, JSON via `--output json`** — table for humans, JSON for scripting.
- **Auto-fetch version on update** — if `--version` omitted in `page update`, fetches the page first to get current version number.
- **ldflags version injection** — `version`, `buildTime`, `commit` set at build time via Makefile.

### Configuration

Required env vars: `CONFLUENCE_URL`, `CONFLUENCE_TOKEN`
Optional: `CCLI_TIMEOUT` (default `30s`), `CCLI_RETRIES` (default `3`)

### Test Patterns

Tests use `httptest.Server` to mock the Confluence API. The shared `testClient()` helper in `internal/api/pages_test.go` creates a test HTTP server + client pair with retries disabled. Follow this pattern for new API tests.

### Linting

golangci-lint v2.4.0 with `version: "2"` config format (`.golangci.yml`). Notable enabled linters: `gosec`, `govet` with shadow detection, `errcheck` with type assertion and blank checks, `prealloc`, `unparam`.

## Key Conventions

- **Module path**: `github.com/greenstevester/confluence-cli`
- **Test files**: `*_test.go` colocated with source
- **Subcommand pattern**: Each `run*()` function owns its own `flag.FlagSet`, parses its own args
- **Output pattern**: CLI functions build `format.*Row`/`format.*Detail` structs, pass to `Formatter`

## REST API Endpoints

| Command | Method | Endpoint |
|---------|--------|----------|
| `page list` | GET | `/rest/api/content` |
| `page get` | GET | `/rest/api/content/{id}` |
| `page create` | POST | `/rest/api/content` |
| `page update` | PUT | `/rest/api/content/{id}` |
| `page delete` | DELETE | `/rest/api/content/{id}` |
| `space list` | GET | `/rest/api/space` |
| `space get` | GET | `/rest/api/space/{key}` |
| `search` | GET | `/rest/api/search` |
| `find` | GET | `/rest/api/search` (with CQL builder + history expand) |
| `pages` | GET | `/rest/api/search` (with CQL builder + history expand) |
