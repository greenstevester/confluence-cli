package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestListSpaces(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/space" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := PaginatedResponse[Space]{
			Results: []Space{
				{Key: "DS", Name: "Demo Space", Type: "global", Status: "current"},
				{Key: "ENG", Name: "Engineering", Type: "global", Status: "current"},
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

	svc := NewSpaceService(c)
	resp, err := svc.ListSpaces(context.Background(), "", "", "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Errorf("expected 2 spaces, got %d", len(resp.Results))
	}
	if resp.Results[0].Key != "DS" {
		t.Errorf("expected key 'DS', got %q", resp.Results[0].Key)
	}
}

func TestGetSpace(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/space/DS" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		space := Space{
			Key:    "DS",
			Name:   "Demo Space",
			Type:   "global",
			Status: "current",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(space); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc := NewSpaceService(c)
	space, err := svc.GetSpace(context.Background(), "DS")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if space.Name != "Demo Space" {
		t.Errorf("expected 'Demo Space', got %q", space.Name)
	}
}
