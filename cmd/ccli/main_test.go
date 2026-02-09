package main

import (
	"testing"
	"time"

	"github.com/greenstevester/confluence-cli/internal/api"
	"github.com/greenstevester/confluence-cli/internal/format"
)

func TestCheckVerboseFlag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"no flags", []string{"page", "list"}, false},
		{"short verbose", []string{"-v", "page", "list"}, true},
		{"long verbose", []string{"--verbose", "page", "list"}, true},
		{"verbose after command", []string{"page", "-v", "list"}, false},
		{"empty args", []string{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkVerboseFlag(tt.args)
			if got != tt.want {
				t.Errorf("checkVerboseFlag(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestFormatTime(t *testing.T) {
	tests := []struct {
		name string
		t    time.Time
		want string
	}{
		{"zero time", time.Time{}, ""},
		{"valid time", time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC), "2025-01-15 10:30"},
		{"midnight", time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), "2025-06-01 00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatTime(tt.t)
			if got != tt.want {
				t.Errorf("formatTime() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDisplayName(t *testing.T) {
	tests := []struct {
		name string
		user *api.User
		want string
	}{
		{"nil user", nil, ""},
		{"display name only", &api.User{DisplayName: "Jane Smith"}, "Jane Smith"},
		{"username only", &api.User{Username: "jsmith"}, "jsmith"},
		{"both prefers display name", &api.User{DisplayName: "Jane Smith", Username: "jsmith"}, "Jane Smith"},
		{"empty user", &api.User{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := displayName(tt.user)
			if got != tt.want {
				t.Errorf("displayName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSearchResultsToRichRows(t *testing.T) {
	createdDate := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)
	modifiedDate := time.Date(2025, 6, 3, 14, 30, 0, 0, time.UTC)

	t.Run("full history", func(t *testing.T) {
		results := []api.SearchResult{
			{
				Title: "Meeting Notes",
				Content: &api.SearchResultContent{
					ID:    "100",
					Title: "Meeting Notes",
					Space: &api.SearchResultSpace{Key: "ENG"},
					History: &api.History{
						CreatedBy:   &api.User{DisplayName: "Jane Smith"},
						CreatedDate: createdDate,
						LastUpdated: &api.LastUpdated{
							By:   &api.User{DisplayName: "Bob Jones"},
							When: modifiedDate,
						},
					},
				},
			},
		}

		rows := searchResultsToRichRows(results)
		if len(rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(rows))
		}
		assertRichRow(t, rows[0], format.RichPageRow{
			ID: "100", Title: "Meeting Notes", Space: "ENG",
			CreatedBy: "Jane Smith", CreatedDate: "2025-01-15 10:00",
			ModifiedBy: "Bob Jones", ModifiedDate: "2025-06-03 14:30",
		})
	})

	t.Run("nil content skipped", func(t *testing.T) {
		results := []api.SearchResult{
			{Title: "Attachment", Content: nil},
			{Title: "Page", Content: &api.SearchResultContent{ID: "200", Title: "Page"}},
		}
		rows := searchResultsToRichRows(results)
		if len(rows) != 1 {
			t.Fatalf("expected 1 row (nil content skipped), got %d", len(rows))
		}
		if rows[0].ID != "200" {
			t.Errorf("expected id '200', got %q", rows[0].ID)
		}
	})

	t.Run("nil history", func(t *testing.T) {
		results := []api.SearchResult{
			{Content: &api.SearchResultContent{ID: "300", Title: "Old Page", History: nil}},
		}
		rows := searchResultsToRichRows(results)
		if len(rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(rows))
		}
		if rows[0].CreatedBy != "" {
			t.Errorf("expected empty createdBy, got %q", rows[0].CreatedBy)
		}
	})

	t.Run("nil space", func(t *testing.T) {
		results := []api.SearchResult{
			{Content: &api.SearchResultContent{ID: "400", Title: "No Space", Space: nil}},
		}
		rows := searchResultsToRichRows(results)
		if rows[0].Space != "" {
			t.Errorf("expected empty space, got %q", rows[0].Space)
		}
	})

	t.Run("history without LastUpdated", func(t *testing.T) {
		results := []api.SearchResult{
			{
				Content: &api.SearchResultContent{
					ID:    "500",
					Title: "New Page",
					History: &api.History{
						CreatedBy:   &api.User{Username: "admin"},
						CreatedDate: createdDate,
					},
				},
			},
		}
		rows := searchResultsToRichRows(results)
		if rows[0].CreatedBy != "admin" {
			t.Errorf("expected createdBy 'admin', got %q", rows[0].CreatedBy)
		}
		if rows[0].ModifiedBy != "" {
			t.Errorf("expected empty modifiedBy, got %q", rows[0].ModifiedBy)
		}
	})

	t.Run("empty results", func(t *testing.T) {
		rows := searchResultsToRichRows(nil)
		if len(rows) != 0 {
			t.Errorf("expected 0 rows, got %d", len(rows))
		}
	})

	t.Run("multiple results", func(t *testing.T) {
		results := []api.SearchResult{
			{Content: &api.SearchResultContent{ID: "1", Title: "Page A"}},
			{Content: &api.SearchResultContent{ID: "2", Title: "Page B"}},
			{Content: &api.SearchResultContent{ID: "3", Title: "Page C"}},
		}
		rows := searchResultsToRichRows(results)
		if len(rows) != 3 {
			t.Fatalf("expected 3 rows, got %d", len(rows))
		}
		for i, want := range []string{"Page A", "Page B", "Page C"} {
			if rows[i].Title != want {
				t.Errorf("row %d: expected title %q, got %q", i, want, rows[i].Title)
			}
		}
	})
}

func assertRichRow(t *testing.T, got, want format.RichPageRow) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("ID: got %q, want %q", got.ID, want.ID)
	}
	if got.Title != want.Title {
		t.Errorf("Title: got %q, want %q", got.Title, want.Title)
	}
	if got.Space != want.Space {
		t.Errorf("Space: got %q, want %q", got.Space, want.Space)
	}
	if got.CreatedBy != want.CreatedBy {
		t.Errorf("CreatedBy: got %q, want %q", got.CreatedBy, want.CreatedBy)
	}
	if got.CreatedDate != want.CreatedDate {
		t.Errorf("CreatedDate: got %q, want %q", got.CreatedDate, want.CreatedDate)
	}
	if got.ModifiedBy != want.ModifiedBy {
		t.Errorf("ModifiedBy: got %q, want %q", got.ModifiedBy, want.ModifiedBy)
	}
	if got.ModifiedDate != want.ModifiedDate {
		t.Errorf("ModifiedDate: got %q, want %q", got.ModifiedDate, want.ModifiedDate)
	}
}
