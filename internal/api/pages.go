package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/greenstevester/confluence-cli/internal/client"
)

const apiPath = "/rest/api"

// PageService provides page operations against the Confluence REST API.
type PageService struct {
	client *client.Client
}

// NewPageService creates a PageService with the given HTTP client.
func NewPageService(c *client.Client) *PageService {
	return &PageService{client: c}
}

// ListPages retrieves pages filtered by the given options.
func (s *PageService) ListPages(ctx context.Context, spaceKey, title, status string, limit int) (*PaginatedResponse[Page], error) {
	q := url.Values{}
	q.Set("type", "page")
	if spaceKey != "" {
		q.Set("spaceKey", spaceKey)
	}
	if title != "" {
		q.Set("title", title)
	}
	if status != "" {
		q.Set("status", status)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	q.Set("expand", "version,space,history,history.lastUpdated")

	var resp PaginatedResponse[Page]
	if err := s.client.Get(ctx, apiPath+"/content", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetPage retrieves a single page by ID.
func (s *PageService) GetPage(ctx context.Context, pageID, expand string) (*Page, error) {
	q := url.Values{}
	if expand != "" {
		q.Set("expand", expand)
	} else {
		q.Set("expand", "version,space,body.storage,history,history.lastUpdated")
	}

	var page Page
	if err := s.client.Get(ctx, apiPath+"/content/"+pageID, q, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// CreatePage creates a new page in the given space.
func (s *PageService) CreatePage(ctx context.Context, spaceKey, title, parentID, body string) (*Page, error) {
	req := CreatePageRequest{
		Type:  "page",
		Title: title,
		Space: SpaceKeyRef{Key: spaceKey},
		Body: CreatePageBody{
			Storage: ContentRepresentation{
				Value:          body,
				Representation: "storage",
			},
		},
		Status: "current",
	}
	if parentID != "" {
		req.Ancestors = []IDRef{{ID: parentID}}
	}

	var page Page
	if err := s.client.Post(ctx, apiPath+"/content", req, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// UpdatePage updates an existing page. If version is 0, it fetches the current version first.
func (s *PageService) UpdatePage(ctx context.Context, pageID, title, body string, version int) (*Page, error) {
	if version == 0 {
		existing, err := s.GetPage(ctx, pageID, "version")
		if err != nil {
			return nil, fmt.Errorf("fetching current version: %w", err)
		}
		if existing.Version != nil {
			version = existing.Version.Number
		}
	}

	req := UpdatePageRequest{
		Type:    "page",
		Title:   title,
		Version: VersionNumber{Number: version + 1},
	}
	if body != "" {
		req.Body = &CreatePageBody{
			Storage: ContentRepresentation{
				Value:          body,
				Representation: "storage",
			},
		}
	}

	var page Page
	if err := s.client.Put(ctx, apiPath+"/content/"+pageID, req, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// DeletePage deletes a page by ID.
func (s *PageService) DeletePage(ctx context.Context, pageID string) error {
	return s.client.Delete(ctx, apiPath+"/content/"+pageID)
}
