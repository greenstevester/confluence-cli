package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/greenstevester/confluence-cli/internal/client"
)

func testClient(handler http.Handler) (*client.Client, *httptest.Server) {
	srv := httptest.NewServer(handler)
	c := client.New(srv.URL, "testtoken", 5*time.Second, 0, "test",
		slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})))
	return c, srv
}

func TestListPages(t *testing.T) {
	createdDate := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)

	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/content" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("spaceKey") != "DS" {
			t.Errorf("expected spaceKey=DS, got %q", r.URL.Query().Get("spaceKey"))
		}
		if r.URL.Query().Get("type") != "page" {
			t.Errorf("expected type=page, got %q", r.URL.Query().Get("type"))
		}

		// Verify expand includes history
		expand := r.URL.Query().Get("expand")
		if !strings.Contains(expand, "history") {
			t.Errorf("expected expand to contain 'history', got %q", expand)
		}

		resp := PaginatedResponse[Page]{
			Results: []Page{
				{
					ID: "1", Title: "Page One", Status: "current",
					History: &History{
						CreatedBy:   &User{DisplayName: "Jane Smith"},
						CreatedDate: createdDate,
					},
				},
				{ID: "2", Title: "Page Two", Status: "current"},
			},
			Size:  2,
			Limit: 25,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc := NewPageService(c)
	resp, err := svc.ListPages(context.Background(), "DS", "", "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(resp.Results))
	}
	if resp.Results[0].Title != "Page One" {
		t.Errorf("expected 'Page One', got %q", resp.Results[0].Title)
	}
	// Verify history was decoded
	if resp.Results[0].History == nil {
		t.Fatal("expected history on first result, got nil")
	}
	if resp.Results[0].History.CreatedBy.DisplayName != "Jane Smith" {
		t.Errorf("expected creator 'Jane Smith', got %q", resp.Results[0].History.CreatedBy.DisplayName)
	}
	// Second page has no history — should be nil-safe
	if resp.Results[1].History != nil {
		t.Errorf("expected nil history on second result")
	}
}

func TestGetPage(t *testing.T) {
	createdDate := time.Date(2025, 3, 10, 9, 0, 0, 0, time.UTC)
	modifiedDate := time.Date(2025, 6, 1, 16, 45, 0, 0, time.UTC)

	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/content/12345" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Verify default expand includes history
		expand := r.URL.Query().Get("expand")
		if !strings.Contains(expand, "history") {
			t.Errorf("expected expand to contain 'history', got %q", expand)
		}

		page := Page{
			ID:      "12345",
			Title:   "Test Page",
			Status:  "current",
			Version: &Version{Number: 3},
			Body: &PageBody{
				Storage: &ContentRepresentation{
					Value:          "<p>Hello</p>",
					Representation: "storage",
				},
			},
			History: &History{
				CreatedBy:   &User{DisplayName: "Alice", Username: "alice"},
				CreatedDate: createdDate,
				LastUpdated: &LastUpdated{
					By:   &User{DisplayName: "Charlie", Username: "charlie"},
					When: modifiedDate,
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(page); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc := NewPageService(c)
	page, err := svc.GetPage(context.Background(), "12345", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.Title != "Test Page" {
		t.Errorf("expected 'Test Page', got %q", page.Title)
	}
	if page.Version.Number != 3 {
		t.Errorf("expected version 3, got %d", page.Version.Number)
	}
	if page.History == nil {
		t.Fatal("expected history, got nil")
	}
	if page.History.CreatedBy.DisplayName != "Alice" {
		t.Errorf("expected creator 'Alice', got %q", page.History.CreatedBy.DisplayName)
	}
	if !page.History.CreatedDate.Equal(createdDate) {
		t.Errorf("expected created date %v, got %v", createdDate, page.History.CreatedDate)
	}
	if page.History.LastUpdated == nil {
		t.Fatal("expected lastUpdated, got nil")
	}
	if page.History.LastUpdated.By.DisplayName != "Charlie" {
		t.Errorf("expected modifier 'Charlie', got %q", page.History.LastUpdated.By.DisplayName)
	}
}

func TestCreatePage(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		var req CreatePageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.Title != "New Page" {
			t.Errorf("expected title 'New Page', got %q", req.Title)
		}
		if req.Space.Key != "DS" {
			t.Errorf("expected space key 'DS', got %q", req.Space.Key)
		}

		page := Page{ID: "999", Title: "New Page", Status: "current"}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(page); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc := NewPageService(c)
	page, err := svc.CreatePage(context.Background(), "DS", "New Page", "", "<p>Content</p>")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.ID != "999" {
		t.Errorf("expected id '999', got %q", page.ID)
	}
}

func TestDeletePage(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/rest/api/content/555" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	svc := NewPageService(c)
	err := svc.DeletePage(context.Background(), "555")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
