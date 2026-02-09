package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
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

		resp := PaginatedResponse[Page]{
			Results: []Page{
				{ID: "1", Title: "Page One", Status: "current"},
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
}

func TestGetPage(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/content/12345" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		page := Page{
			ID:     "12345",
			Title:  "Test Page",
			Status: "current",
			Version: &Version{Number: 3},
			Body: &PageBody{
				Storage: &ContentRepresentation{
					Value:          "<p>Hello</p>",
					Representation: "storage",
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
