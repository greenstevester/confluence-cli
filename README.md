# ccli — Confluence CLI

Lightweight CLI for Atlassian Confluence Server/Data Center. Single binary, zero external dependencies, built with Go.

## Quick Start

```bash
export CONFLUENCE_URL=http://localhost:8090
export CONFLUENCE_TOKEN=your-personal-access-token

ccli space list
ccli page list --space-key DS
ccli page get 12345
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

```bash
# List all spaces
ccli space list

# List pages in a space as JSON
ccli page list --space-key DS --output json

# Get page content
ccli page get 12345 --expand body.storage

# Create a page
ccli page create --space-key DS --title "My Page" --body "<p>Hello</p>"

# Create a page from file
ccli page create --space-key DS --title "My Page" --body-file content.html

# Update a page (auto-fetches current version)
ccli page update 12345 --title "Updated Title" --body "<p>New content</p>"

# Delete with confirmation skip
ccli page delete 12345 --confirm

# CQL search with JSON output piped to jq
ccli search "type=page and space=DS" --output json | jq '.results[].title'
```

## License

MIT
