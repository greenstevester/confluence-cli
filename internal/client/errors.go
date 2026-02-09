// Package client provides a shared HTTP client for the Confluence REST API.
package client

import (
	"errors"
	"fmt"
)

// APIError represents an error response from the Confluence API.
type APIError struct {
	StatusCode int
	Operation  string
	Body       string
}

func (e *APIError) Error() string {
	switch e.StatusCode {
	case 401:
		return "Authentication failed - check Confluence API credentials"
	case 403:
		return fmt.Sprintf("Permission denied for operation: %s", e.Operation)
	case 404:
		return fmt.Sprintf("Resource not found: %s", e.Operation)
	case 429:
		return "Rate limited by Confluence API"
	default:
		if e.StatusCode >= 500 {
			return fmt.Sprintf("Confluence server error (HTTP %d)", e.StatusCode)
		}
		if e.Body != "" {
			return fmt.Sprintf("Confluence API error (HTTP %d): %s - %s", e.StatusCode, e.Operation, e.Body)
		}
		return fmt.Sprintf("Confluence API error (HTTP %d): %s", e.StatusCode, e.Operation)
	}
}

// IsNotFound returns true if the error is a 404 API error.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 404
}

// IsAuthError returns true if the error is a 401 or 403 API error.
func IsAuthError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && (apiErr.StatusCode == 401 || apiErr.StatusCode == 403)
}

// IsRateLimited returns true if the error is a 429 API error.
func IsRateLimited(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 429
}
