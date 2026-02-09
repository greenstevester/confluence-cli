// Package config handles configuration loading from environment variables and .env files.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds the Confluence connection configuration.
type Config struct {
	URL     string
	Token   string
	Timeout time.Duration
	Retries int
}

// Load reads configuration from .env file (if present) then environment variables.
// Required: CONFLUENCE_URL, CONFLUENCE_TOKEN.
func Load() (*Config, error) {
	loadDotEnv(".env")

	url := os.Getenv("CONFLUENCE_URL")
	if url == "" {
		return nil, fmt.Errorf("CONFLUENCE_URL is required")
	}
	url = strings.TrimRight(url, "/")

	token := os.Getenv("CONFLUENCE_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("CONFLUENCE_TOKEN is required")
	}

	timeout := 30 * time.Second
	if v := os.Getenv("CCLI_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid CCLI_TIMEOUT %q: %w", v, err)
		}
		timeout = d
	}

	retries := 3
	if v := os.Getenv("CCLI_RETRIES"); v != "" {
		n := 0
		for _, c := range v {
			if c < '0' || c > '9' {
				return nil, fmt.Errorf("invalid CCLI_RETRIES %q: must be a number", v)
			}
			n = n*10 + int(c-'0')
		}
		retries = n
	}

	return &Config{
		URL:     url,
		Token:   token,
		Timeout: timeout,
		Retries: retries,
	}, nil
}

// loadDotEnv reads KEY=VALUE pairs from a file, ignoring comments and blank lines.
func loadDotEnv(path string) {
	// #nosec G304 - path is a hardcoded constant ".env"
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		// Strip surrounding quotes
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		// Only set if not already set in environment
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}
