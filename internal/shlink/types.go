// SPDX-License-Identifier: GPL-3.0-only
package shlink

import (
	"context"
	"time"
)

// ShlinkClient defines the interface for interacting with the Shlink API
type ShlinkClient interface {
	Create(ctx context.Context, req CreateRequest) (*ShortURL, error)
	List(ctx context.Context, domain string) ([]ShortURL, error)
}

// CreateRequest represents a request to create a short URL
type CreateRequest struct {
	LongURL      string   `json:"longUrl"`
	CustomSlug   string   `json:"customSlug,omitempty"`
	Domain       string   `json:"domain,omitempty"`
	ValidSince   string   `json:"validSince,omitempty"`
	ValidUntil   string   `json:"validUntil,omitempty"`
	MaxVisits    int      `json:"maxVisits,omitempty"`
	FindIfExists bool     `json:"findIfExists,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	Title        string   `json:"title,omitempty"`
	Crawlable    bool     `json:"crawlable,omitempty"`
	ForwardQuery bool     `json:"forwardQuery,omitempty"`
}

// ShortURL represents a short URL from the Shlink API
// Preserves all fields returned by the API
type ShortURL struct {
	ShortCode      string         `json:"shortCode"`
	ShortURL       string         `json:"shortUrl"`
	LongURL        string         `json:"longUrl"`
	DeviceLongUrls DeviceLongUrls `json:"deviceLongUrls,omitempty"`
	DateCreated    time.Time      `json:"dateCreated"`
	VisitsSummary  VisitsSummary  `json:"visitsSummary,omitempty"`
	Tags           []string       `json:"tags"`
	Meta           Meta           `json:"meta,omitempty"`
	Domain         *string        `json:"domain"`
	Title          *string        `json:"title"`
	Crawlable      bool           `json:"crawlable"`
	ForwardQuery   bool           `json:"forwardQuery"`
}

// DeviceLongUrls represents device-specific long URLs
type DeviceLongUrls struct {
	Android string `json:"android,omitempty"`
	IOS     string `json:"ios,omitempty"`
	Desktop string `json:"desktop,omitempty"`
}

// VisitsSummary represents visit statistics
type VisitsSummary struct {
	Total   int `json:"total"`
	NonBots int `json:"nonBots"`
	Bots    int `json:"bots"`
}

// Meta represents metadata for a short URL
type Meta struct {
	ValidSince *time.Time `json:"validSince,omitempty"`
	ValidUntil *time.Time `json:"validUntil,omitempty"`
	MaxVisits  *int       `json:"maxVisits,omitempty"`
}

// ListResponse represents the response from listing short URLs
type ListResponse struct {
	ShortUrls  ShortURLs  `json:"shortUrls"`
	Pagination Pagination `json:"pagination"`
}

// ShortURLs wraps the array of short URLs
type ShortURLs struct {
	Data []ShortURL `json:"data"`
}

// Pagination contains pagination metadata
type Pagination struct {
	CurrentPage        int `json:"currentPage"`
	PagesCount         int `json:"pagesCount"`
	ItemsPerPage       int `json:"itemsPerPage"`
	ItemsInCurrentPage int `json:"itemsInCurrentPage"`
	TotalItems         int `json:"totalItems"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Type   string `json:"type"`
	Detail string `json:"detail"`
	Title  string `json:"title"`
	Status int    `json:"status"`
}
