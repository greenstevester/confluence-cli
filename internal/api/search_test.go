package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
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
