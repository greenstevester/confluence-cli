package config

import (
	"os"
	"testing"
)

func TestLoad_MissingURL(t *testing.T) {
	clearEnv(t)
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing CONFLUENCE_URL")
	}
}

func TestLoad_MissingToken(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFLUENCE_URL", "http://localhost:8090")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing CONFLUENCE_TOKEN")
	}
}

func TestLoad_Defaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFLUENCE_URL", "http://localhost:8090/")
	t.Setenv("CONFLUENCE_TOKEN", "mytoken")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.URL != "http://localhost:8090" {
		t.Errorf("URL trailing slash not stripped: got %q", cfg.URL)
	}
	if cfg.Timeout.Seconds() != 30 {
		t.Errorf("expected 30s timeout, got %v", cfg.Timeout)
	}
	if cfg.Retries != 3 {
		t.Errorf("expected 3 retries, got %d", cfg.Retries)
	}
}

func TestLoad_CustomTimeout(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFLUENCE_URL", "http://localhost:8090")
	t.Setenv("CONFLUENCE_TOKEN", "mytoken")
	t.Setenv("CCLI_TIMEOUT", "10s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Timeout.Seconds() != 10 {
		t.Errorf("expected 10s timeout, got %v", cfg.Timeout)
	}
}

func TestLoad_InvalidTimeout(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFLUENCE_URL", "http://localhost:8090")
	t.Setenv("CONFLUENCE_TOKEN", "mytoken")
	t.Setenv("CCLI_TIMEOUT", "notaduration")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid timeout")
	}
}

func TestLoad_InvalidRetries(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFLUENCE_URL", "http://localhost:8090")
	t.Setenv("CONFLUENCE_TOKEN", "mytoken")
	t.Setenv("CCLI_RETRIES", "abc")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid retries")
	}
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"CONFLUENCE_URL", "CONFLUENCE_TOKEN",
		"CCLI_TIMEOUT", "CCLI_RETRIES",
	} {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}
}
