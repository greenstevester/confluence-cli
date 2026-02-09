# CLAUDE.md

This file provides guidance to Claude Code when working with code in this repository.

## Project Overview

Go CLI (`ccli`) for Atlassian Confluence Server/Data Center. Single binary, zero external dependencies (stdlib only), targets Go 1.25.

## Build and Development Commands

```bash
make build              # Build for current platform → build/ccli
make build-windows      # Cross-compile for Windows AMD64
make build-macos        # Cross-compile for macOS (Intel + Apple Silicon)
make build-all          # Build for Linux/macOS/Windows (amd64+arm64)
make test               # Run all tests with race detection
make test-short         # Run short tests
make lint               # Run golangci-lint
make ci                 # Full CI pipeline: clean, mod, fmt, vet, lint, test, build
make coverage           # Generate coverage report
```

## Architecture

### Three-Layer Pattern

```
CLI (cmd/ccli/main.go)  →  API Layer (internal/api/)  →  HTTP Client (internal/client/)
```

- **`cmd/ccli/main.go`**: Entry point, two-level subcommand dispatch (`ccli page list`, `ccli space get`), flag parsing
- **`internal/api/`**: Typed API functions — build query params, call client, decode JSON responses
- **`internal/client/`**: Shared HTTP client with Bearer auth, retry on 429/5xx, 10MB response limit
- **`internal/config/`**: .env file loading + environment variable config
- **`internal/format/`**: Table (tabwriter) and JSON output formatters
- **`internal/banner/`**: Version banner display

### Key Design Decisions

- **Zero external dependencies** — stdlib only (`net/http`, `encoding/json`, `text/tabwriter`, `flag`, `log/slog`)
- **Bearer token auth** — `Authorization: Bearer <PAT>`, matching the Java MCP server
- **Two-level subcommands** — resource-grouped: `ccli page list`, `ccli space get`, `ccli search`
- **Table default, JSON via `--output json`** — table for humans, JSON for scripting
- **Auto-fetch version on update** — if `--version` omitted, GET the page first
- **Retry with exponential backoff** — on 429 and 5xx (1s→2s→4s, max 3 retries)

### Configuration Priority

`.env` file (CWD) → Environment variables → error if required fields missing

Required: `CONFLUENCE_URL`, `CONFLUENCE_TOKEN`

### Error Handling

`APIError` struct with sentinel checks: `IsNotFound()`, `IsAuthError()`, `IsRateLimited()`.
Error messages match the Java server: 401→"Authentication failed", 403→"Permission denied", etc.

## Key Conventions

- **No external dependencies** — stdlib only
- **Test naming**: `*_test.go` colocated with source
- **ldflags version injection**: `version`, `buildTime`, `commit` set at build time
- **Base module**: `github.com/greenstevester/confluence-cli`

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
