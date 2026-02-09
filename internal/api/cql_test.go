package api

import "testing"

func TestBuildCQL(t *testing.T) {
	tests := []struct {
		name   string
		params CQLParams
		want   string
	}{
		{
			name:   "empty params defaults to type page",
			params: CQLParams{},
			want:   `type = "page"`,
		},
		{
			name:   "simple text search",
			params: CQLParams{Text: "meeting minutes"},
			want:   `type = "page" AND text ~ "meeting minutes"`,
		},
		{
			name:   "wildcard text search",
			params: CQLParams{Text: "CSA*"},
			want:   `type = "page" AND text ~ "CSA*"`,
		},
		{
			name:   "title only search",
			params: CQLParams{Text: "deployment", TitleOnly: true},
			want:   `type = "page" AND title = "deployment"`,
		},
		{
			name:   "title only with wildcard",
			params: CQLParams{Text: "Meeting*", TitleOnly: true},
			want:   `type = "page" AND title ~ "Meeting*"`,
		},
		{
			name:   "title filter exact",
			params: CQLParams{Title: "CSA Meeting Minutes"},
			want:   `type = "page" AND title = "CSA Meeting Minutes"`,
		},
		{
			name:   "title filter wildcard",
			params: CQLParams{Title: "Meeting*"},
			want:   `type = "page" AND title ~ "Meeting*"`,
		},
		{
			name:   "space filter",
			params: CQLParams{Space: "ENG"},
			want:   `type = "page" AND space = "ENG"`,
		},
		{
			name:   "contributor filter",
			params: CQLParams{Contributor: "jsmith"},
			want:   `type = "page" AND contributor = "jsmith"`,
		},
		{
			name:   "creator filter",
			params: CQLParams{Creator: "jsmith"},
			want:   `type = "page" AND creator = "jsmith"`,
		},
		{
			name: "combined filters",
			params: CQLParams{
				Text:        "report",
				Space:       "ENG",
				Contributor: "jsmith",
			},
			want: `type = "page" AND text ~ "report" AND space = "ENG" AND contributor = "jsmith"`,
		},
		{
			name:   "custom content type",
			params: CQLParams{ContentType: "blogpost", Space: "ENG"},
			want:   `type = "blogpost" AND space = "ENG"`,
		},
		{
			name: "all filters combined",
			params: CQLParams{
				Text:    "budget",
				Title:   "Q4*",
				Space:   "FIN",
				Creator: "admin",
			},
			want: `type = "page" AND text ~ "budget" AND title ~ "Q4*" AND space = "FIN" AND creator = "admin"`,
		},
		{
			name:   "question mark wildcard in title",
			params: CQLParams{Title: "Meeting?"},
			want:   `type = "page" AND title ~ "Meeting?"`,
		},
		{
			name:   "question mark wildcard in text",
			params: CQLParams{Text: "h?llo"},
			want:   `type = "page" AND text ~ "h?llo"`,
		},
		{
			name: "text and title combined",
			params: CQLParams{
				Text:  "budget",
				Title: "Q4 Report",
			},
			want: `type = "page" AND text ~ "budget" AND title = "Q4 Report"`,
		},
		{
			name:   "title-only flag without text has no effect",
			params: CQLParams{TitleOnly: true, Space: "ENG"},
			want:   `type = "page" AND space = "ENG"`,
		},
		{
			name: "contributor and creator together",
			params: CQLParams{
				Contributor: "jsmith",
				Creator:     "admin",
			},
			want: `type = "page" AND contributor = "jsmith" AND creator = "admin"`,
		},
		{
			name:   "space with special characters",
			params: CQLParams{Space: "MY SPACE"},
			want:   `type = "page" AND space = "MY SPACE"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildCQL(tt.params)
			if got != tt.want {
				t.Errorf("BuildCQL() =\n  %q\nwant:\n  %q", got, tt.want)
			}
		})
	}
}

func TestHasWildcard(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"hello", false},
		{"hello*", true},
		{"h?llo", true},
		{"*", true},
		{"?", true},
		{"", false},
		{"no wildcards here", false},
		{"start*end?middle", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := hasWildcard(tt.input)
			if got != tt.want {
				t.Errorf("hasWildcard(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
