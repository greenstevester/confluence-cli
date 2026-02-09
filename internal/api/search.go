package api

import (
	"context"
	"net/url"
	"strconv"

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
	return s.search(ctx, cql, "", limit, start)
}

// SearchWithHistory executes a CQL query with expanded history metadata.
func (s *SearchService) SearchWithHistory(ctx context.Context, cql string, limit, start int) (*SearchResponse, error) {
	return s.search(ctx, cql, "content.history,content.history.lastUpdated,content.space,content.version", limit, start)
}

func (s *SearchService) search(ctx context.Context, cql, expand string, limit, start int) (*SearchResponse, error) {
	q := url.Values{}
	q.Set("cql", cql)
	if expand != "" {
		q.Set("expand", expand)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if start > 0 {
		q.Set("start", strconv.Itoa(start))
	}

	var resp SearchResponse
	if err := s.client.Get(ctx, apiPath+"/search", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
