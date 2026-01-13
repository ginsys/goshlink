// SPDX-License-Identifier: GPL-3.0-only
package shlink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client is a Shlink API client
// Client implements the ShlinkClient interface
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new Shlink API client
// baseURL should be the base URL without /rest/v3 (e.g., https://s.example.com)
func NewClient(baseURL, apiKey string) *Client {
	// Normalize base URL: strip any existing /rest/v3, strip trailing slash, append /rest/v3
	baseURL = strings.TrimSuffix(baseURL, "/rest/v3")
	baseURL = strings.TrimRight(baseURL, "/")
	baseURL = baseURL + "/rest/v3"

	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Create creates a new short URL
func (c *Client) Create(ctx context.Context, req CreateRequest) (*ShortURL, error) {
	// Prepare request body
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/short-urls", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("X-Api-Key", c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseErrorResponse(resp.StatusCode, respBody)
	}

	// Parse success response
	var shortURL ShortURL
	if err := json.Unmarshal(respBody, &shortURL); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w (body: %s)", err, string(respBody))
	}

	return &shortURL, nil
}

// List retrieves all short URLs with automatic pagination
// If domain is non-empty, it filters by that domain
func (c *Client) List(ctx context.Context, domain string) ([]ShortURL, error) {
	var allShortURLs []ShortURL
	page := 1
	itemsPerPage := 200

	for {
		// Build query parameters
		params := url.Values{}
		params.Set("page", strconv.Itoa(page))
		params.Set("itemsPerPage", strconv.Itoa(itemsPerPage))
		if domain != "" {
			params.Set("domain", domain)
		}

		// Create HTTP request
		reqURL := fmt.Sprintf("%s/short-urls?%s", c.baseURL, params.Encode())
		httpReq, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}

		// Set headers
		httpReq.Header.Set("X-Api-Key", c.apiKey)

		// Execute request
		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("executing request: %w", err)
		}

		// Read response body
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading response body: %w", err)
		}

		// Check status code
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, parseErrorResponse(resp.StatusCode, respBody)
		}

		// Parse response
		var listResp ListResponse
		if err := json.Unmarshal(respBody, &listResp); err != nil {
			return nil, fmt.Errorf("unmarshaling response: %w (body: %s)", err, string(respBody))
		}

		// Append short URLs
		allShortURLs = append(allShortURLs, listResp.ShortUrls.Data...)

		// Check if we've fetched all pages
		if page >= listResp.Pagination.PagesCount {
			break
		}

		page++
	}

	return allShortURLs, nil
}

// parseErrorResponse attempts to parse an error response
func parseErrorResponse(statusCode int, body []byte) error {
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		// Failed to parse as structured error, return raw body
		return fmt.Errorf("HTTP %d: %s", statusCode, string(body))
	}

	// Use title if available, otherwise fall back to type
	title := errResp.Title
	if title == "" {
		title = errResp.Type
	}

	// Return structured error
	return fmt.Errorf("HTTP %d: %s - %s", statusCode, title, errResp.Detail)
}
