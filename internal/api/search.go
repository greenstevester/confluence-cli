package api

import (
	"context"
	"fmt"
	"net/url"

	"github.com/greenstevester/confluence-cli/internal/client"
)

// SearchService provides CQL search against the Confluence REST API.
type SearchService struct {
	client *client.Client
}

// NewSearchService creates a SearchService with the given HTTP client.
func NewSearchService(c *client.Client) *SearchService {
	return &SearchService{client: c}
}

// Search executes a CQL query and returns matching results.
func (s *SearchService) Search(ctx context.Context, cql string, limit, start int) (*SearchResponse, error) {
	q := url.Values{}
	q.Set("cql", cql)
	if limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", limit))
	}
	if start > 0 {
		q.Set("start", fmt.Sprintf("%d", start))
	}

	var resp SearchResponse
	if err := s.client.Get(ctx, apiPath+"/search", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
