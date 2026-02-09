package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSearch(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/search" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		cql := r.URL.Query().Get("cql")
		if cql != "type=page and space=DS" {
			t.Errorf("expected CQL query, got %q", cql)
		}

		resp := SearchResponse{
			Results: []SearchResult{
				{
					Title:   "Found Page",
					Excerpt: "This is a <b>matching</b> excerpt",
					Content: &SearchResultContent{
						ID:     "100",
						Type:   "page",
						Status: "current",
						Title:  "Found Page",
						Space: &SearchResultSpace{
							Key:  "DS",
							Name: "Demo Space",
						},
					},
				},
			},
			TotalSize:      1,
			Size:           1,
			Limit:          25,
			CQLQuery:       "type=page and space=DS",
			SearchDuration: 42,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc := NewSearchService(c)
	resp, err := svc.Search(context.Background(), "type=page and space=DS", 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(resp.Results))
	}
	if resp.Results[0].Title != "Found Page" {
		t.Errorf("expected 'Found Page', got %q", resp.Results[0].Title)
	}
	if resp.TotalSize != 1 {
		t.Errorf("expected totalSize 1, got %d", resp.TotalSize)
	}
}

func TestSearchWithHistory(t *testing.T) {
	createdDate := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)
	modifiedDate := time.Date(2025, 6, 3, 14, 30, 0, 0, time.UTC)

	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/search" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Verify expand parameter includes history
		expand := r.URL.Query().Get("expand")
		if !strings.Contains(expand, "content.history") {
			t.Errorf("expected expand to contain content.history, got %q", expand)
		}
		if !strings.Contains(expand, "content.space") {
			t.Errorf("expected expand to contain content.space, got %q", expand)
		}

		resp := SearchResponse{
			Results: []SearchResult{
				{
					Title:   "Meeting Notes",
					Excerpt: "Weekly meeting notes",
					Content: &SearchResultContent{
						ID:     "200",
						Type:   "page",
						Status: "current",
						Title:  "Meeting Notes",
						Space: &SearchResultSpace{
							Key:  "ENG",
							Name: "Engineering",
						},
						History: &History{
							CreatedBy:   &User{DisplayName: "Jane Smith", Username: "jsmith"},
							CreatedDate: createdDate,
							LastUpdated: &LastUpdated{
								By:   &User{DisplayName: "Bob Jones", Username: "bjones"},
								When: modifiedDate,
							},
						},
						Version: &Version{Number: 5},
					},
				},
			},
			TotalSize: 1,
			Size:      1,
			Limit:     25,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc := NewSearchService(c)
	resp, err := svc.SearchWithHistory(context.Background(), `type = "page"`, 25, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Results))
	}

	content := resp.Results[0].Content
	if content == nil {
		t.Fatal("expected content, got nil")
	}
	if content.History == nil {
		t.Fatal("expected history, got nil")
	}
	if content.History.CreatedBy == nil || content.History.CreatedBy.DisplayName != "Jane Smith" {
		t.Errorf("expected creator 'Jane Smith', got %+v", content.History.CreatedBy)
	}
	if !content.History.CreatedDate.Equal(createdDate) {
		t.Errorf("expected created date %v, got %v", createdDate, content.History.CreatedDate)
	}
	if content.History.LastUpdated == nil || content.History.LastUpdated.By.DisplayName != "Bob Jones" {
		t.Errorf("expected modifier 'Bob Jones', got %+v", content.History.LastUpdated)
	}
}
