# ccli — Confluence CLI

Lightweight CLI for Atlassian Confluence Server/Data Center. Single binary, zero external dependencies, built with Go.

## Quick Start

```bash
export CONFLUENCE_URL=http://localhost:8090
export CONFLUENCE_TOKEN=your-personal-access-token

ccli space list
ccli page list --space-key DS
ccli page get 12345
ccli find "meeting minutes" --space ENG
ccli pages --contributor jsmith --space ENG
ccli search "type=page and space=DS"
```

## Installation

### Download Binary

Download from [GitHub Releases](https://github.com/greenstevester/confluence-cli/releases).

### Build from Source

```bash
git clone https://github.com/greenstevester/confluence-cli.git
cd confluence-cli
make build
./build/ccli version
```

## Commands

```
ccli find           <keywords> [--space KEY] [--title-only] [--contributor USER] [--creator USER] [--limit N]
ccli pages          --space KEY [--title PATTERN] [--contributor USER] [--creator USER] [--limit N]

ccli page list      --space-key KEY [--title T] [--status S] [--limit N] [--output json]
ccli page get       <id> [--expand body.storage] [--output json]
ccli page create    --space-key KEY --title T [--parent-id ID] [--body HTML | --body-file F]
ccli page update    <id> [--title T] [--body HTML | --body-file F] [--version N]
ccli page delete    <id> [--confirm]

ccli space list     [--key K] [--type T] [--status S] [--limit N] [--output json]
ccli space get      <key> [--output json]

ccli search         "CQL query" [--limit N] [--start N] [--output json]

ccli version
ccli help
```

### Global Flags

| Flag | Description |
|------|-------------|
| `-v`, `--verbose` | Enable debug logging |
| `-o`, `--output` | Output format: `table` (default), `json` |

## Configuration

Set environment variables or use a `.env` file in the current directory:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `CONFLUENCE_URL` | Yes | — | Confluence base URL |
| `CONFLUENCE_TOKEN` | Yes | — | Personal access token |
| `CCLI_TIMEOUT` | No | `30s` | Request timeout |
| `CCLI_RETRIES` | No | `3` | Max retries on 429/5xx |

## Examples

### Finding pages with `find`

`find` does full-text keyword search across page content. Results include creator and modifier info.

```bash
# Simple keyword search
ccli find "meeting minutes"
# Output:
# ID      TITLE                  SPACE  CREATED BY    CREATED           MODIFIED BY    MODIFIED
# 12345   CSA Meeting Minutes    ENG    Jane Smith    2025-01-15 10:00  Bob Jones      2025-06-03 14:30
# 12400   Q3 Meeting Minutes     ENG    Alice Wong    2025-04-01 09:00  Alice Wong     2025-04-15 11:20

# Wildcard search scoped to a space
ccli find "CSA*" --space ENG

# Search title field only (faster — skips body content)
ccli find "deployment" --title-only

# Find pages a specific user has touched (created or edited)
ccli find "report" --contributor jsmith

# Find pages a specific user created
ccli find "onboarding" --creator alice --space HR

# Combine with JSON output for scripting
ccli find "budget" --space FIN --output json | jq '.results[].title'

# Paginate through results
ccli find "test" --limit 10 --start 0    # first 10
ccli find "test" --limit 10 --start 10   # next 10
```

### Listing pages with `pages`

`pages` does structured filtering without needing keywords. Useful for browsing by space, author, or title pattern.

```bash
# All pages in a space
ccli pages --space ENG

# Find pages by title pattern (supports * and ? wildcards)
ccli pages --title "Meeting*"

# All pages by a specific contributor
ccli pages --contributor jsmith

# Combined: pages in a space by a specific creator
ccli pages --space ENG --creator jsmith

# Exact title match
ccli pages --title "Q4 Budget Report"

# JSON output for scripting
ccli pages --space DS --output json | jq '.results[] | {id, title, createdBy}'
```

### Enriched `page` commands

Existing page commands now show creator/modifier metadata.

```bash
# List pages — now shows who created/modified each page
ccli page list --space-key DS
# Output:
# ID      TITLE          SPACE  CREATED BY    CREATED           MODIFIED BY    MODIFIED
# 100     Getting Started  DS   Admin         2024-06-01 10:00  Jane Smith     2025-01-20 14:30

# Get page detail — shows full history
ccli page get 12345
# Output:
# ID:           12345
# Title:        CSA Meeting Minutes
# Space:        ENG
# Status:       current
# Version:      5
# Created By:   Jane Smith
# Created:      2025-01-15 10:00
# Modified By:  Bob Jones
# Modified:     2025-06-03 14:30
# URL:          http://confluence/rest/api/content/12345
```

### Creating and modifying pages

```bash
# Create a page
ccli page create --space-key DS --title "My Page" --body "<p>Hello</p>"

# Create a page from file
ccli page create --space-key DS --title "My Page" --body-file content.html

# Update a page (auto-fetches current version)
ccli page update 12345 --title "Updated Title" --body "<p>New content</p>"

# Delete with confirmation skip
ccli page delete 12345 --confirm
```

### Raw CQL search

For power users who want full CQL control, `search` remains unchanged.

```bash
# Raw CQL query
ccli search "type=page and space=DS"

# CQL with JSON output piped to jq
ccli search "type=page and space=DS" --output json | jq '.results[].title'

# Complex CQL
ccli search "type=page and label=important and lastModified > now('-30d')"
```

## Claude Code Skill (`/ccli`)

ccli includes a [Claude Code](https://claude.ai/claude-code) skill that lets Claude interact with your Confluence instance using natural language. Install the skill globally and invoke it with `/ccli` in any Claude Code session.

### Setup

```bash
# 1. Build the binary
make build

# 2. Put it on your PATH
ln -sf "$(pwd)/build/ccli" /usr/local/bin/ccli

# 3. Install the skill (already included at ~/.claude/skills/ccli/)
#    Verify it's detected:
#    In Claude Code, type /ccli — it should appear in autocomplete

# 4. Set your Confluence credentials
export CONFLUENCE_URL=http://your-confluence:8090
export CONFLUENCE_TOKEN=your-personal-access-token
```

### Usage Examples

The `/ccli` skill translates natural language into CLI commands. Here are real-world scenarios:

**1. Search for pages by keyword**

> You: `/ccli` find all pages about "deployment procedures"
>
> Claude runs: `ccli find "deployment procedures"`

**2. Scope a search to a specific space**

> You: `/ccli` search for "meeting minutes" in the Engineering space
>
> Claude runs: `ccli find "meeting minutes" --space ENG`

**3. Find everything a user has contributed to**

> You: `/ccli` what pages has jsmith worked on?
>
> Claude runs: `ccli pages --contributor jsmith`

**4. List all pages in a space**

> You: `/ccli` show me all pages in the DS space
>
> Claude runs: `ccli pages --space DS`

**5. Find pages by title pattern**

> You: `/ccli` find pages with titles starting with "CSA Meeting"
>
> Claude runs: `ccli pages --title "CSA Meeting*"`

**6. Get a specific page with its content**

> You: `/ccli` show me the content of page 12345
>
> Claude runs: `ccli page get 12345 --expand body.storage`

**7. Create a new page**

> You: `/ccli` create a page called "Sprint Retro 2026-02" in the ENG space with a template
>
> Claude runs: `ccli page create --space-key ENG --title "Sprint Retro 2026-02" --body "<h2>What went well</h2><ul><li></li></ul><h2>What to improve</h2><ul><li></li></ul>"`

**8. Update an existing page**

> You: `/ccli` update page 12345 with a new title "Q4 Budget Report — Final"
>
> Claude runs: `ccli page update 12345 --title "Q4 Budget Report — Final"`

**9. Get JSON output for scripting**

> You: `/ccli` list all pages in FIN space as JSON and extract just the titles
>
> Claude runs: `ccli pages --space FIN --output json | jq '.results[].title'`

**10. Find pages created by a specific user in a space**

> You: `/ccli` show me pages created by alice in the HR space
>
> Claude runs: `ccli pages --space HR --creator alice`

**11. Run a raw CQL query**

> You: `/ccli` search for pages labeled "important" that were modified in the last 30 days
>
> Claude runs: `ccli search "type=page and label=important and lastModified > now('-30d')"`

**12. Browse available spaces**

> You: `/ccli` what spaces are available?
>
> Claude runs: `ccli space list`

### How Claude Chooses the Right Command

| What you ask | Command Claude uses |
|---|---|
| "find pages about X" | `ccli find "X"` |
| "pages by jsmith" / "what did jsmith write?" | `ccli pages --contributor jsmith` |
| "all pages in space X" | `ccli pages --space X` |
| "pages titled Meeting*" | `ccli pages --title "Meeting*"` |
| "show me page 12345" | `ccli page get 12345` |
| "create a page about X" | `ccli page create ...` |
| "list spaces" | `ccli space list` |
| Raw CQL or advanced queries | `ccli search "..."` |

## License

MIT
