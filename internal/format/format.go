// Package format provides output formatting for CLI results.
package format

import "io"

// Mode determines the output format.
type Mode string

const (
	ModeTable Mode = "table"
	ModeJSON  Mode = "json"
)

// ParseMode converts a string to a Mode, defaulting to table.
func ParseMode(s string) Mode {
	switch s {
	case "json":
		return ModeJSON
	default:
		return ModeTable
	}
}

// Formatter writes structured data to an output writer.
type Formatter interface {
	FormatPages(w io.Writer, pages []PageRow) error
	FormatPage(w io.Writer, page PageDetail) error
	FormatSpaces(w io.Writer, spaces []SpaceRow) error
	FormatSpace(w io.Writer, space SpaceDetail) error
	FormatSearch(w io.Writer, results []SearchRow, totalSize int) error
	FormatMessage(w io.Writer, msg string) error
}

// New returns a Formatter for the given mode.
func New(mode Mode) Formatter {
	if mode == ModeJSON {
		return &JSONFormatter{}
	}
	return &TableFormatter{}
}

// PageRow holds page data for list display.
type PageRow struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Space   string `json:"space"`
	Status  string `json:"status"`
	Version int    `json:"version"`
}

// PageDetail holds full page data for single-page display.
type PageDetail struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Space   string `json:"space"`
	Status  string `json:"status"`
	Version int    `json:"version"`
	Body    string `json:"body,omitempty"`
	URL     string `json:"url,omitempty"`
}

// SpaceRow holds space data for list display.
type SpaceRow struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

// SpaceDetail holds full space data for single-space display.
type SpaceDetail struct {
	ID          int    `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
}

// SearchRow holds a search result for list display.
type SearchRow struct {
	Title   string  `json:"title"`
	Type    string  `json:"type"`
	Space   string  `json:"space"`
	Excerpt string  `json:"excerpt"`
	URL     string  `json:"url"`
	Score   float64 `json:"score,omitempty"`
}
