// ccli is a lightweight CLI for Atlassian Confluence Server/Data Center.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/greenstevester/confluence-cli/internal/api"
	"github.com/greenstevester/confluence-cli/internal/banner"
	"github.com/greenstevester/confluence-cli/internal/client"
	"github.com/greenstevester/confluence-cli/internal/config"
	"github.com/greenstevester/confluence-cli/internal/format"
)

var (
	version   = "dev"
	buildTime = "unknown"
	commit    = "unknown"

	verbose bool
	logger  *slog.Logger
)

func main() {
	// Check for verbose flag early
	verbose = checkVerboseFlag(os.Args[1:])
	setupLogger(verbose)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "version":
		if verbose {
			banner.Print(version, commit, buildTime)
		} else {
			banner.PrintSimple(version)
		}
		return
	case "help", "-h", "--help":
		printUsage()
		return
	case "page":
		runPageCommand(os.Args[2:])
	case "space":
		runSpaceCommand(os.Args[2:])
	case "search":
		runSearchCommand(os.Args[2:])
	case "find":
		runFindCommand(os.Args[2:])
	case "pages":
		runPagesCommand(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "ccli - Confluence CLI %s\n\n", version)
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  ccli find           Full-text search with filters\n")
	fmt.Fprintf(os.Stderr, "  ccli pages          List/filter pages by metadata\n")
	fmt.Fprintf(os.Stderr, "  ccli page list      List pages in a space\n")
	fmt.Fprintf(os.Stderr, "  ccli page get       Get a page by ID\n")
	fmt.Fprintf(os.Stderr, "  ccli page create    Create a new page\n")
	fmt.Fprintf(os.Stderr, "  ccli page update    Update an existing page\n")
	fmt.Fprintf(os.Stderr, "  ccli page delete    Delete a page\n")
	fmt.Fprintf(os.Stderr, "  ccli space list     List spaces\n")
	fmt.Fprintf(os.Stderr, "  ccli space get      Get a space by key\n")
	fmt.Fprintf(os.Stderr, "  ccli search         Search with raw CQL\n")
	fmt.Fprintf(os.Stderr, "  ccli version        Show version\n")
	fmt.Fprintf(os.Stderr, "  ccli help           Show this help\n")
	fmt.Fprintf(os.Stderr, "\nGlobal flags:\n")
	fmt.Fprintf(os.Stderr, "  -v, --verbose       Verbose output\n")
	fmt.Fprintf(os.Stderr, "  -o, --output        Output format: table, json (default: table)\n")
	fmt.Fprintf(os.Stderr, "\nEnvironment:\n")
	fmt.Fprintf(os.Stderr, "  CONFLUENCE_URL       Confluence base URL (required)\n")
	fmt.Fprintf(os.Stderr, "  CONFLUENCE_TOKEN     Personal access token (required)\n")
	fmt.Fprintf(os.Stderr, "  CCLI_TIMEOUT         Request timeout (default: 30s)\n")
	fmt.Fprintf(os.Stderr, "  CCLI_RETRIES         Max retries (default: 3)\n")
}

// checkVerboseFlag scans args for verbose flags without full parsing.
func checkVerboseFlag(args []string) bool {
	for _, arg := range args {
		if arg == "-v" || arg == "--verbose" {
			return true
		}
		if !strings.HasPrefix(arg, "-") {
			break
		}
	}
	return false
}

func setupLogger(verbose bool) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	logger = slog.New(handler)
	slog.SetDefault(logger)
}

func newClientFromConfig() (*client.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	return client.New(cfg.URL, cfg.Token, cfg.Timeout, cfg.Retries, version, logger), nil
}

func makeContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

func exitOnError(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// formatTime formats a time.Time as "2006-01-02 15:04" or returns "" for zero values.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04")
}

// displayName returns the best available name for a User, or "" if nil.
func displayName(u *api.User) string {
	if u == nil {
		return ""
	}
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

// --- Page commands ---

func runPageCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli page <list|get|create|update|delete>\n")
		os.Exit(1)
	}

	subcmd := args[0]
	rest := args[1:]

	switch subcmd {
	case "list":
		runPageList(rest)
	case "get":
		runPageGet(rest)
	case "create":
		runPageCreate(rest)
	case "update":
		runPageUpdate(rest)
	case "delete":
		runPageDelete(rest)
	case "help", "-h", "--help":
		fmt.Fprintf(os.Stderr, "Usage: ccli page <list|get|create|update|delete>\n")
	default:
		fmt.Fprintf(os.Stderr, "Unknown page command: %s\n", subcmd)
		os.Exit(1)
	}
}

func runPageList(args []string) {
	fs := flag.NewFlagSet("page list", flag.ExitOnError)
	var spaceKey, title, status, output string
	var limit int
	fs.StringVar(&spaceKey, "space-key", "", "Space key to filter by")
	fs.StringVar(&title, "title", "", "Filter by page title")
	fs.StringVar(&status, "status", "", "Filter by status (current, draft, archived)")
	fs.IntVar(&limit, "limit", 25, "Maximum number of results")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewPageService(c)
	resp, err := svc.ListPages(ctx, spaceKey, title, status, limit)
	exitOnError(err)

	rows := make([]format.RichPageRow, len(resp.Results))
	for i, p := range resp.Results {
		spaceLabel := ""
		if p.Space != nil {
			spaceLabel = p.Space.Key
		}
		row := format.RichPageRow{
			ID:    p.ID,
			Title: p.Title,
			Space: spaceLabel,
		}
		if p.History != nil {
			row.CreatedBy = displayName(p.History.CreatedBy)
			row.CreatedDate = formatTime(p.History.CreatedDate)
			if p.History.LastUpdated != nil {
				row.ModifiedBy = displayName(p.History.LastUpdated.By)
				row.ModifiedDate = formatTime(p.History.LastUpdated.When)
			}
		}
		rows[i] = row
	}

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatRichPages(os.Stdout, rows))
}

func runPageGet(args []string) {
	fs := flag.NewFlagSet("page get", flag.ExitOnError)
	var expand, output string
	fs.StringVar(&expand, "expand", "", "Fields to expand (e.g., body.storage)")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	remaining := fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli page get <id> [--expand body.storage] [--output json]\n")
		os.Exit(1)
	}
	pageID := remaining[0]

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewPageService(c)
	page, err := svc.GetPage(ctx, pageID, expand)
	exitOnError(err)

	spaceLabel := ""
	if page.Space != nil {
		spaceLabel = page.Space.Key
	}
	ver := 0
	if page.Version != nil {
		ver = page.Version.Number
	}
	bodyContent := ""
	if page.Body != nil && page.Body.Storage != nil {
		bodyContent = page.Body.Storage.Value
	}

	detail := format.PageDetail{
		ID:      page.ID,
		Title:   page.Title,
		Space:   spaceLabel,
		Status:  page.Status,
		Version: ver,
		Body:    bodyContent,
		URL:     page.Links.Self,
	}
	if page.History != nil {
		detail.CreatedBy = displayName(page.History.CreatedBy)
		detail.CreatedDate = formatTime(page.History.CreatedDate)
		if page.History.LastUpdated != nil {
			detail.ModifiedBy = displayName(page.History.LastUpdated.By)
			detail.ModifiedDate = formatTime(page.History.LastUpdated.When)
		}
	}

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatPage(os.Stdout, detail))
}

func runPageCreate(args []string) {
	fs := flag.NewFlagSet("page create", flag.ExitOnError)
	var spaceKey, title, parentID, body, bodyFile, output string
	fs.StringVar(&spaceKey, "space-key", "", "Space key (required)")
	fs.StringVar(&title, "title", "", "Page title (required)")
	fs.StringVar(&parentID, "parent-id", "", "Parent page ID")
	fs.StringVar(&body, "body", "", "Page body HTML")
	fs.StringVar(&bodyFile, "body-file", "", "Read body from file")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	if spaceKey == "" || title == "" {
		fmt.Fprintf(os.Stderr, "Usage: ccli page create --space-key KEY --title TITLE [--parent-id ID] [--body HTML | --body-file FILE]\n")
		os.Exit(1)
	}

	if bodyFile != "" {
		// #nosec G304 - user-provided file path is expected
		data, err := os.ReadFile(bodyFile)
		exitOnError(err)
		body = string(data)
	}
	if body == "" {
		body = "<p></p>"
	}

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewPageService(c)
	page, err := svc.CreatePage(ctx, spaceKey, title, parentID, body)
	exitOnError(err)

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatMessage(os.Stdout, fmt.Sprintf("Created page %s: %s", page.ID, page.Title)))
}

func runPageUpdate(args []string) {
	fs := flag.NewFlagSet("page update", flag.ExitOnError)
	var title, body, bodyFile, output string
	var pageVersion int
	fs.StringVar(&title, "title", "", "New page title")
	fs.StringVar(&body, "body", "", "New page body HTML")
	fs.StringVar(&bodyFile, "body-file", "", "Read body from file")
	fs.IntVar(&pageVersion, "version", 0, "Current page version (auto-fetched if omitted)")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	remaining := fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli page update <id> [--title TITLE] [--body HTML | --body-file FILE] [--version N]\n")
		os.Exit(1)
	}
	pageID := remaining[0]

	if bodyFile != "" {
		// #nosec G304 - user-provided file path is expected
		data, err := os.ReadFile(bodyFile)
		exitOnError(err)
		body = string(data)
	}

	c, err := newClientFromConfig()
	exitOnError(err)

	// If no title provided, fetch current page to preserve it
	if title == "" {
		ctx, cancel := makeContext()
		existing, getErr := api.NewPageService(c).GetPage(ctx, pageID, "version")
		cancel()
		exitOnError(getErr)
		title = existing.Title
		if pageVersion == 0 && existing.Version != nil {
			pageVersion = existing.Version.Number
		}
	}

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewPageService(c)
	page, err := svc.UpdatePage(ctx, pageID, title, body, pageVersion)
	exitOnError(err)

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatMessage(os.Stdout, fmt.Sprintf("Updated page %s: %s", page.ID, page.Title)))
}

func runPageDelete(args []string) {
	fs := flag.NewFlagSet("page delete", flag.ExitOnError)
	var confirm bool
	fs.BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")
	exitOnError(fs.Parse(args))

	remaining := fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli page delete <id> [--confirm]\n")
		os.Exit(1)
	}
	pageID := remaining[0]

	if !confirm {
		fmt.Fprintf(os.Stderr, "Delete page %s? (use --confirm to skip this prompt) [y/N]: ", pageID)
		var answer string
		if _, err := fmt.Scanln(&answer); err != nil {
			fmt.Fprintln(os.Stderr, "Cancelled")
			return
		}
		if answer != "y" && answer != "Y" && answer != "yes" {
			fmt.Fprintln(os.Stderr, "Cancelled")
			return
		}
	}

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewPageService(c)
	exitOnError(svc.DeletePage(ctx, pageID))

	fmt.Fprintf(os.Stdout, "Deleted page %s\n", pageID)
}

// --- Space commands ---

func runSpaceCommand(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli space <list|get>\n")
		os.Exit(1)
	}

	subcmd := args[0]
	rest := args[1:]

	switch subcmd {
	case "list":
		runSpaceList(rest)
	case "get":
		runSpaceGet(rest)
	case "help", "-h", "--help":
		fmt.Fprintf(os.Stderr, "Usage: ccli space <list|get>\n")
	default:
		fmt.Fprintf(os.Stderr, "Unknown space command: %s\n", subcmd)
		os.Exit(1)
	}
}

func runSpaceList(args []string) {
	fs := flag.NewFlagSet("space list", flag.ExitOnError)
	var key, spaceType, status, output string
	var limit int
	fs.StringVar(&key, "key", "", "Filter by space key")
	fs.StringVar(&spaceType, "type", "", "Filter by type (global, personal)")
	fs.StringVar(&status, "status", "", "Filter by status (current, archived)")
	fs.IntVar(&limit, "limit", 25, "Maximum number of results")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewSpaceService(c)
	resp, err := svc.ListSpaces(ctx, key, spaceType, status, limit)
	exitOnError(err)

	rows := make([]format.SpaceRow, len(resp.Results))
	for i, s := range resp.Results {
		rows[i] = format.SpaceRow{
			Key:    s.Key,
			Name:   s.Name,
			Type:   s.Type,
			Status: s.Status,
		}
	}

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatSpaces(os.Stdout, rows))
}

func runSpaceGet(args []string) {
	fs := flag.NewFlagSet("space get", flag.ExitOnError)
	var output string
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	remaining := fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli space get <key> [--output json]\n")
		os.Exit(1)
	}
	spaceKey := remaining[0]

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewSpaceService(c)
	space, err := svc.GetSpace(ctx, spaceKey)
	exitOnError(err)

	desc := ""
	if space.Description != nil && space.Description.Plain != nil {
		desc = space.Description.Plain.Value
	}

	detail := format.SpaceDetail{
		ID:          space.ID,
		Key:         space.Key,
		Name:        space.Name,
		Type:        space.Type,
		Status:      space.Status,
		Description: desc,
		URL:         space.Links.Self,
	}

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatSpace(os.Stdout, detail))
}

// --- Search command ---

func runSearchCommand(args []string) {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	var output string
	var limit, start int
	fs.IntVar(&limit, "limit", 25, "Maximum number of results")
	fs.IntVar(&start, "start", 0, "Start index for pagination")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	remaining := fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli search \"CQL query\" [--limit N] [--start N] [--output json]\n")
		os.Exit(1)
	}
	cql := strings.Join(remaining, " ")

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewSearchService(c)
	resp, err := svc.Search(ctx, cql, limit, start)
	exitOnError(err)

	rows := make([]format.SearchRow, len(resp.Results))
	for i, r := range resp.Results {
		space := ""
		resultType := r.EntityType
		if r.Content != nil {
			resultType = r.Content.Type
			if r.Content.Space != nil {
				space = r.Content.Space.Key
			}
		}
		rows[i] = format.SearchRow{
			Title:   r.Title,
			Type:    resultType,
			Space:   space,
			Excerpt: r.Excerpt,
			URL:     r.URL,
			Score:   r.Score,
		}
	}

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatSearch(os.Stdout, rows, resp.TotalSize))
}

// --- Find command ---

func runFindCommand(args []string) {
	fs := flag.NewFlagSet("find", flag.ExitOnError)
	var space, contributor, creator, output string
	var titleOnly bool
	var limit, start int
	fs.StringVar(&space, "space", "", "Filter by space key")
	fs.StringVar(&contributor, "contributor", "", "Filter by contributor username")
	fs.StringVar(&creator, "creator", "", "Filter by creator username")
	fs.BoolVar(&titleOnly, "title-only", false, "Search title field only")
	fs.IntVar(&limit, "limit", 25, "Maximum number of results")
	fs.IntVar(&start, "start", 0, "Start index for pagination")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	remaining := fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: ccli find <keywords> [--space KEY] [--title-only] [--contributor USER] [--creator USER] [--limit N]\n")
		os.Exit(1)
	}
	text := strings.Join(remaining, " ")

	cql := api.BuildCQL(api.CQLParams{
		Text:        text,
		TitleOnly:   titleOnly,
		Space:       space,
		Contributor: contributor,
		Creator:     creator,
	})

	logger.Debug("find command", "cql", cql)

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewSearchService(c)
	resp, err := svc.SearchWithHistory(ctx, cql, limit, start)
	exitOnError(err)

	rows := searchResultsToRichRows(resp.Results)

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatRichPages(os.Stdout, rows))
}

// --- Pages command ---

func runPagesCommand(args []string) {
	fs := flag.NewFlagSet("pages", flag.ExitOnError)
	var space, title, contributor, creator, output string
	var limit, start int
	fs.StringVar(&space, "space", "", "Filter by space key")
	fs.StringVar(&title, "title", "", "Filter by title (supports * ? wildcards)")
	fs.StringVar(&contributor, "contributor", "", "Filter by contributor username")
	fs.StringVar(&creator, "creator", "", "Filter by creator username")
	fs.IntVar(&limit, "limit", 25, "Maximum number of results")
	fs.IntVar(&start, "start", 0, "Start index for pagination")
	fs.StringVar(&output, "output", "table", "Output format: table, json")
	fs.StringVar(&output, "o", "table", "Output format (shorthand)")
	exitOnError(fs.Parse(args))

	params := api.CQLParams{
		Title:       title,
		Space:       space,
		Contributor: contributor,
		Creator:     creator,
	}

	// Require at least one filter
	if space == "" && title == "" && contributor == "" && creator == "" {
		fmt.Fprintf(os.Stderr, "Usage: ccli pages --space KEY [--title PATTERN] [--contributor USER] [--creator USER] [--limit N]\n")
		fmt.Fprintf(os.Stderr, "At least one filter flag is required.\n")
		os.Exit(1)
	}

	cql := api.BuildCQL(params)

	logger.Debug("pages command", "cql", cql)

	c, err := newClientFromConfig()
	exitOnError(err)

	ctx, cancel := makeContext()
	defer cancel()

	svc := api.NewSearchService(c)
	resp, err := svc.SearchWithHistory(ctx, cql, limit, start)
	exitOnError(err)

	rows := searchResultsToRichRows(resp.Results)

	f := format.New(format.ParseMode(output))
	exitOnError(f.FormatRichPages(os.Stdout, rows))
}

// searchResultsToRichRows converts search results to rich page rows for display.
func searchResultsToRichRows(results []api.SearchResult) []format.RichPageRow {
	rows := make([]format.RichPageRow, 0, len(results))
	for _, r := range results {
		if r.Content == nil {
			continue
		}
		c := r.Content
		row := format.RichPageRow{
			ID:    c.ID,
			Title: c.Title,
		}
		if c.Space != nil {
			row.Space = c.Space.Key
		}
		if c.History != nil {
			row.CreatedBy = displayName(c.History.CreatedBy)
			row.CreatedDate = formatTime(c.History.CreatedDate)
			if c.History.LastUpdated != nil {
				row.ModifiedBy = displayName(c.History.LastUpdated.By)
				row.ModifiedDate = formatTime(c.History.LastUpdated.When)
			}
		}
		rows = append(rows, row)
	}
	return rows
}
