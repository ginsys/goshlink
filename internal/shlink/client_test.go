// SPDX-License-Identifier: GPL-3.0-only
package shlink

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient_URLNormalization(t *testing.T) {
	tests := []struct {
		name        string
		inputURL    string
		expectedURL string
	}{
		{
			name:        "simple domain",
			inputURL:    "https://s.example.com",
			expectedURL: "https://s.example.com/rest/v3",
		},
		{
			name:        "domain with trailing slash",
			inputURL:    "https://s.example.com/",
			expectedURL: "https://s.example.com/rest/v3",
		},
		{
			name:        "domain with subpath",
			inputURL:    "https://s.example.com/shlink",
			expectedURL: "https://s.example.com/shlink/rest/v3",
		},
		{
			name:        "domain with subpath and trailing slash",
			inputURL:    "https://s.example.com/shlink/",
			expectedURL: "https://s.example.com/shlink/rest/v3",
		},
		{
			name:        "domain with multiple subpaths",
			inputURL:    "https://example.com/apps/shlink",
			expectedURL: "https://example.com/apps/shlink/rest/v3",
		},
		{
			name:        "domain with multiple subpaths and trailing slash",
			inputURL:    "https://example.com/apps/shlink/",
			expectedURL: "https://example.com/apps/shlink/rest/v3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(tt.inputURL, "test-key")

			if client.baseURL != tt.expectedURL {
				t.Errorf("expected baseURL %q, got %q", tt.expectedURL, client.baseURL)
			}
		})
	}
}

func TestClient_Create(t *testing.T) {
	t.Run("successful creation", func(t *testing.T) {
		// Create test server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify request
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if r.URL.Path != "/rest/v3/short-urls" {
				t.Errorf("expected /rest/v3/short-urls, got %s", r.URL.Path)
			}
			if r.Header.Get("X-Api-Key") != "test-key" {
				t.Errorf("expected X-Api-Key header")
			}

			// Send response
			response := ShortURL{
				ShortCode: "abc123",
				ShortURL:  "https://s.example.com/abc123",
				LongURL:   "https://example.com",
				Domain:    stringPtr("s.example.com"),
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-key")
		ctx := context.Background()
		req := CreateRequest{
			LongURL:    "https://example.com",
			CustomSlug: "abc123",
		}

		result, err := client.Create(ctx, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.ShortCode != "abc123" {
			t.Errorf("expected shortCode abc123, got %s", result.ShortCode)
		}
		if result.LongURL != "https://example.com" {
			t.Errorf("expected longURL https://example.com, got %s", result.LongURL)
		}
	})

	t.Run("API error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"type":"INVALID_SLUG","detail":"Custom slug already exists"}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-key")
		ctx := context.Background()
		req := CreateRequest{
			LongURL:    "https://example.com",
			CustomSlug: "taken",
		}

		_, err := client.Create(ctx, req)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestClient_List(t *testing.T) {
	t.Run("successful list", func(t *testing.T) {
		callCount := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			callCount++

			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}
			if r.Header.Get("X-Api-Key") != "test-key" {
				t.Errorf("expected X-Api-Key header")
			}

			// Return different responses for pagination
			if callCount == 1 {
				response := ListResponse{
					ShortUrls: ShortURLs{
						Data: []ShortURL{
							{ShortCode: "link1", ShortURL: "https://s.example.com/link1", LongURL: "https://example.com/1"},
							{ShortCode: "link2", ShortURL: "https://s.example.com/link2", LongURL: "https://example.com/2"},
						},
					},
					Pagination: Pagination{
						CurrentPage:  1,
						PagesCount:   2,
						ItemsPerPage: 2,
						TotalItems:   3,
					},
				}
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			} else {
				response := ListResponse{
					ShortUrls: ShortURLs{
						Data: []ShortURL{
							{ShortCode: "link3", ShortURL: "https://s.example.com/link3", LongURL: "https://example.com/3"},
						},
					},
					Pagination: Pagination{
						CurrentPage:  2,
						PagesCount:   2,
						ItemsPerPage: 2,
						TotalItems:   3,
					},
				}
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-key")
		ctx := context.Background()

		results, err := client.List(ctx, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 3 {
			t.Errorf("expected 3 results, got %d", len(results))
		}

		if callCount != 2 {
			t.Errorf("expected 2 API calls for pagination, got %d", callCount)
		}
	})

	t.Run("with domain filter", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			domain := r.URL.Query().Get("domain")
			if domain != "example.com" {
				t.Errorf("expected domain=example.com, got %s", domain)
			}

			response := ListResponse{
				ShortUrls: ShortURLs{
					Data: []ShortURL{
						{ShortCode: "link1", ShortURL: "https://example.com/link1", LongURL: "https://example.com/1"},
					},
				},
				Pagination: Pagination{
					CurrentPage:  1,
					PagesCount:   1,
					ItemsPerPage: 200,
					TotalItems:   1,
				},
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-key")
		ctx := context.Background()

		results, err := client.List(ctx, "example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 1 {
			t.Errorf("expected 1 result, got %d", len(results))
		}
	})
}

// stringPtr returns a pointer to the given string
func stringPtr(s string) *string {
	return &s
}
