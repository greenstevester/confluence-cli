package client

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestGet_Success(t *testing.T) {
	expected := map[string]string{"key": "value"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer testtoken" {
			t.Errorf("missing or wrong auth header: %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("User-Agent") != "ccli/test" {
			t.Errorf("wrong user-agent: %s", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(expected); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "testtoken", 5*time.Second, 0, "test", testLogger())
	var result map[string]string
	err := c.Get(context.Background(), "/test", nil, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["key"] != "value" {
		t.Errorf("expected value, got %q", result["key"])
	}
}

func TestGet_404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		if _, err := w.Write([]byte(`{"message":"not found"}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "testtoken", 5*time.Second, 0, "test", testLogger())
	var result map[string]string
	err := c.Get(context.Background(), "/missing", nil, &result)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Errorf("expected not found error, got: %v", err)
	}
}

func TestGet_401(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := New(srv.URL, "badtoken", 5*time.Second, 0, "test", testLogger())
	var result map[string]string
	err := c.Get(context.Background(), "/auth", nil, &result)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsAuthError(err) {
		t.Errorf("expected auth error, got: %v", err)
	}
}

func TestGet_RetryOn5xx(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := attempts.Add(1)
		if n <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			if _, err := w.Write([]byte("temporarily unavailable")); err != nil {
				t.Errorf("write response: %v", err)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "testtoken", 5*time.Second, 3, "test", testLogger())
	var result map[string]string
	err := c.Get(context.Background(), "/retry", nil, &result)
	if err != nil {
		t.Fatalf("unexpected error after retries: %v", err)
	}
	if result["status"] != "ok" {
		t.Errorf("expected ok, got %q", result["status"])
	}
	if attempts.Load() != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts.Load())
	}
}

func TestPost_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if body["title"] != "Test Page" {
			t.Errorf("expected title 'Test Page', got %q", body["title"])
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"id": "123", "title": "Test Page"}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "testtoken", 5*time.Second, 0, "test", testLogger())
	var result map[string]string
	err := c.Post(context.Background(), "/create", map[string]string{"title": "Test Page"}, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["id"] != "123" {
		t.Errorf("expected id 123, got %q", result["id"])
	}
}

func TestDelete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := New(srv.URL, "testtoken", 5*time.Second, 0, "test", testLogger())
	err := c.Delete(context.Background(), "/delete/123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAPIError_Messages(t *testing.T) {
	tests := []struct {
		code     int
		op       string
		expected string
	}{
		{401, "get page", "Authentication failed - check Confluence API credentials"},
		{403, "delete page", "Permission denied for operation: delete page"},
		{404, "get page 123", "Resource not found: get page 123"},
		{429, "list pages", "Rate limited by Confluence API"},
		{500, "search", "Confluence server error (HTTP 500)"},
		{400, "create page", "Confluence API error (HTTP 400): create page"},
	}

	for _, tt := range tests {
		e := &APIError{StatusCode: tt.code, Operation: tt.op}
		if e.Error() != tt.expected {
			t.Errorf("status %d: expected %q, got %q", tt.code, tt.expected, e.Error())
		}
	}
}

func TestErrorSentinels(t *testing.T) {
	notFound := &APIError{StatusCode: 404, Operation: "test"}
	auth401 := &APIError{StatusCode: 401, Operation: "test"}
	auth403 := &APIError{StatusCode: 403, Operation: "test"}
	rateLimited := &APIError{StatusCode: 429, Operation: "test"}

	if !IsNotFound(notFound) {
		t.Error("expected IsNotFound to be true for 404")
	}
	if !IsAuthError(auth401) {
		t.Error("expected IsAuthError to be true for 401")
	}
	if !IsAuthError(auth403) {
		t.Error("expected IsAuthError to be true for 403")
	}
	if !IsRateLimited(rateLimited) {
		t.Error("expected IsRateLimited to be true for 429")
	}
	if IsNotFound(auth401) {
		t.Error("expected IsNotFound to be false for 401")
	}
}
