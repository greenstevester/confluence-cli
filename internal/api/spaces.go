package api

import (
	"context"
	"fmt"
	"net/url"

	"github.com/greenstevester/confluence-cli/internal/client"
)

// SpaceService provides space operations against the Confluence REST API.
type SpaceService struct {
	client *client.Client
}

// NewSpaceService creates a SpaceService with the given HTTP client.
func NewSpaceService(c *client.Client) *SpaceService {
	return &SpaceService{client: c}
}

// ListSpaces retrieves spaces filtered by the given options.
func (s *SpaceService) ListSpaces(ctx context.Context, key, spaceType, status string, limit int) (*PaginatedResponse[Space], error) {
	q := url.Values{}
	if key != "" {
		q.Set("spaceKey", key)
	}
	if spaceType != "" {
		q.Set("type", spaceType)
	}
	if status != "" {
		q.Set("status", status)
	}
	if limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", limit))
	}

	var resp PaginatedResponse[Space]
	if err := s.client.Get(ctx, apiPath+"/space", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSpace retrieves a single space by key.
func (s *SpaceService) GetSpace(ctx context.Context, spaceKey string) (*Space, error) {
	q := url.Values{}
	q.Set("expand", "description.plain")

	var space Space
	if err := s.client.Get(ctx, apiPath+"/space/"+spaceKey, q, &space); err != nil {
		return nil, err
	}
	return &space, nil
}
