// Package api provides typed access to the Confluence REST API.
package api

import "time"

// PaginatedResponse wraps a list of results with pagination links.
type PaginatedResponse[T any] struct {
	Results []T           `json:"results"`
	Start   int           `json:"start"`
	Limit   int           `json:"limit"`
	Size    int           `json:"size"`
	Links   ResponseLinks `json:"_links"`
}

// ResponseLinks holds API pagination and self-referencing links.
type ResponseLinks struct {
	Next    string `json:"next,omitempty"`
	Base    string `json:"base,omitempty"`
	Self    string `json:"self,omitempty"`
	Context string `json:"context,omitempty"`
}

// Page represents a Confluence page in list results.
type Page struct {
	ID        string        `json:"id"`
	Type      string        `json:"type"`
	Status    string        `json:"status"`
	Title     string        `json:"title"`
	Space     *PageSpace    `json:"space,omitempty"`
	Version   *Version      `json:"version,omitempty"`
	Body      *PageBody     `json:"body,omitempty"`
	History   *History      `json:"history,omitempty"`
	Links     ResponseLinks `json:"_links"`
	Ancestors []PageRef     `json:"ancestors,omitempty"`
}

// PageSpace is the embedded space object in a page response.
type PageSpace struct {
	ID     int           `json:"id"`
	Key    string        `json:"key"`
	Name   string        `json:"name"`
	Type   string        `json:"type"`
	Status string        `json:"status"`
	Links  ResponseLinks `json:"_links"`
}

// PageRef is a lightweight page reference (used in ancestors, children).
type PageRef struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

// PageBody holds page content in various representations.
type PageBody struct {
	Storage *ContentRepresentation `json:"storage,omitempty"`
	View    *ContentRepresentation `json:"view,omitempty"`
}

// ContentRepresentation holds a body value and its representation type.
type ContentRepresentation struct {
	Value          string `json:"value"`
	Representation string `json:"representation"`
}

// Version holds content version metadata.
type Version struct {
	Number    int       `json:"number"`
	When      time.Time `json:"when,omitempty"`
	Message   string    `json:"message,omitempty"`
	MinorEdit bool      `json:"minorEdit"`
	By        *User     `json:"by,omitempty"`
}

// User is a Confluence user reference.
type User struct {
	Type        string `json:"type"`
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

// History holds page creation and modification metadata.
type History struct {
	CreatedBy   *User        `json:"createdBy,omitempty"`
	CreatedDate time.Time    `json:"createdDate,omitempty"`
	LastUpdated *LastUpdated `json:"lastUpdated,omitempty"`
}

// LastUpdated holds the most recent modification info.
type LastUpdated struct {
	By   *User     `json:"by,omitempty"`
	When time.Time `json:"when,omitempty"`
}

// Space represents a Confluence space.
type Space struct {
	ID          int               `json:"id"`
	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Status      string            `json:"status"`
	Description *SpaceDescription `json:"description,omitempty"`
	Links       ResponseLinks     `json:"_links"`
}

// SpaceDescription holds space description in different formats.
type SpaceDescription struct {
	Plain *ContentRepresentation `json:"plain,omitempty"`
	View  *ContentRepresentation `json:"view,omitempty"`
}

// SearchResponse is the response from the Confluence search endpoint.
type SearchResponse struct {
	Results        []SearchResult `json:"results"`
	Start          int            `json:"start"`
	Limit          int            `json:"limit"`
	Size           int            `json:"size"`
	TotalSize      int            `json:"totalSize"`
	CQLQuery       string         `json:"cqlQuery"`
	SearchDuration int            `json:"searchDuration"`
	Links          ResponseLinks  `json:"_links"`
}

// SearchResult is an individual search hit.
type SearchResult struct {
	Content               *SearchResultContent   `json:"content,omitempty"`
	Title                 string                 `json:"title"`
	Excerpt               string                 `json:"excerpt"`
	URL                   string                 `json:"url"`
	EntityType            string                 `json:"entityType"`
	LastModified          time.Time              `json:"lastModified,omitempty"`
	FriendlyLastModified  string                 `json:"friendlyLastModified,omitempty"`
	Score                 float64                `json:"score,omitempty"`
	ResultGlobalContainer *SearchResultContainer `json:"resultGlobalContainer,omitempty"`
}

// SearchResultContent holds the content details inside a search result.
type SearchResultContent struct {
	ID      string             `json:"id"`
	Type    string             `json:"type"`
	Status  string             `json:"status"`
	Title   string             `json:"title"`
	Space   *SearchResultSpace `json:"space,omitempty"`
	History *History           `json:"history,omitempty"`
	Version *Version           `json:"version,omitempty"`
	Links   *SearchResultLinks `json:"_links,omitempty"`
}

// SearchResultSpace is the space info embedded in a search result.
type SearchResultSpace struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

// SearchResultLinks holds links for a search result content item.
type SearchResultLinks struct {
	WebUI  string `json:"webui,omitempty"`
	Self   string `json:"self,omitempty"`
	TinyUI string `json:"tinyui,omitempty"`
}

// SearchResultContainer holds the global container of a search result.
type SearchResultContainer struct {
	Title      string `json:"title"`
	DisplayURL string `json:"displayUrl"`
}

// CreatePageRequest is the JSON body for creating a Confluence page.
type CreatePageRequest struct {
	Type      string         `json:"type"`
	Title     string         `json:"title"`
	Space     SpaceKeyRef    `json:"space"`
	Ancestors []IDRef        `json:"ancestors,omitempty"`
	Body      CreatePageBody `json:"body"`
	Status    string         `json:"status,omitempty"`
}

// SpaceKeyRef is a reference to a space by key.
type SpaceKeyRef struct {
	Key string `json:"key"`
}

// IDRef is a reference to an entity by ID.
type IDRef struct {
	ID string `json:"id"`
}

// CreatePageBody wraps the storage representation for page creation.
type CreatePageBody struct {
	Storage ContentRepresentation `json:"storage"`
}

// UpdatePageRequest is the JSON body for updating a Confluence page.
type UpdatePageRequest struct {
	Type      string          `json:"type"`
	Title     string          `json:"title"`
	Version   VersionNumber   `json:"version"`
	Ancestors []IDRef         `json:"ancestors,omitempty"`
	Body      *CreatePageBody `json:"body,omitempty"`
	Status    string          `json:"status,omitempty"`
}

// VersionNumber wraps a version number for update requests.
type VersionNumber struct {
	Number int `json:"number"`
}
