package api

import (
	"fmt"
	"strings"
)

// CQLParams holds parameters for building a CQL query string.
type CQLParams struct {
	Text        string // Full-text search keywords
	Title       string // Title filter (exact or wildcard with * ?)
	TitleOnly   bool   // If true, search text only in title field
	Space       string // Space key filter
	Contributor string // Username who created or modified
	Creator     string // Username who created
	ContentType string // Content type (default: "page")
}

// BuildCQL constructs a CQL query string from the given parameters.
func BuildCQL(p CQLParams) string {
	var clauses []string

	contentType := p.ContentType
	if contentType == "" {
		contentType = "page"
	}
	clauses = append(clauses, fmt.Sprintf("type = %q", contentType))

	if p.Text != "" {
		if p.TitleOnly {
			clauses = append(clauses, titleClause(p.Text))
		} else {
			clauses = append(clauses, textClause(p.Text))
		}
	}

	if p.Title != "" {
		clauses = append(clauses, titleClause(p.Title))
	}

	if p.Space != "" {
		clauses = append(clauses, fmt.Sprintf("space = %q", p.Space))
	}

	if p.Contributor != "" {
		clauses = append(clauses, fmt.Sprintf("contributor = %q", p.Contributor))
	}

	if p.Creator != "" {
		clauses = append(clauses, fmt.Sprintf("creator = %q", p.Creator))
	}

	return strings.Join(clauses, " AND ")
}

// hasWildcard reports whether s contains CQL wildcard characters.
func hasWildcard(s string) bool {
	return strings.ContainsAny(s, "*?")
}

// titleClause builds a CQL clause for the title field.
func titleClause(val string) string {
	if hasWildcard(val) {
		return fmt.Sprintf("title ~ %q", val)
	}
	return fmt.Sprintf("title = %q", val)
}

// textClause builds a CQL clause for full-text search.
// CQL full-text search always uses the ~ (contains) operator.
func textClause(val string) string {
	return fmt.Sprintf("text ~ %q", val)
}
