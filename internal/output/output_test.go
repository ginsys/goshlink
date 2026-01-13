// SPDX-License-Identifier: GPL-3.0-only
package output

import (
	"testing"

	"github.com/ginsys/goshlink/internal/shlink"
)

func TestParseMode(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    OutputMode
		wantErr bool
	}{
		{
			name:    "plain lowercase",
			input:   "plain",
			want:    ModePlain,
			wantErr: false,
		},
		{
			name:    "plain uppercase",
			input:   "PLAIN",
			want:    ModePlain,
			wantErr: false,
		},
		{
			name:    "json lowercase",
			input:   "json",
			want:    ModeJSON,
			wantErr: false,
		},
		{
			name:    "json uppercase",
			input:   "JSON",
			want:    ModeJSON,
			wantErr: false,
		},
		{
			name:    "invalid mode",
			input:   "invalid",
			want:    "",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMode(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseMode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDomain(t *testing.T) {
	tests := []struct {
		name  string
		input *string
		want  string
	}{
		{
			name:  "nil domain",
			input: nil,
			want:  "",
		},
		{
			name:  "non-nil domain",
			input: stringPtr("example.com"),
			want:  "example.com",
		},
		{
			name:  "empty string domain",
			input: stringPtr(""),
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDomain(tt.input)
			if got != tt.want {
				t.Errorf("getDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSortShortURLs(t *testing.T) {
	tests := []struct {
		name     string
		input    []shlink.ShortURL
		listSort string
		want     []string // Expected order of shortCodes
	}{
		{
			name:     "domain,path - sort by domain primary",
			listSort: "domain,path",
			input: []shlink.ShortURL{
				{ShortCode: "link1", Domain: stringPtr("z.example.com")},
				{ShortCode: "link2", Domain: stringPtr("a.example.com")},
				{ShortCode: "link3", Domain: stringPtr("m.example.com")},
			},
			want: []string{"link2", "link3", "link1"},
		},
		{
			name:     "domain,path - sort by shortCode secondary",
			listSort: "domain,path",
			input: []shlink.ShortURL{
				{ShortCode: "zebra", Domain: stringPtr("example.com")},
				{ShortCode: "apple", Domain: stringPtr("example.com")},
				{ShortCode: "middle", Domain: stringPtr("example.com")},
			},
			want: []string{"apple", "middle", "zebra"},
		},
		{
			name:     "domain,path - combined domain and shortCode sort",
			listSort: "domain,path",
			input: []shlink.ShortURL{
				{ShortCode: "link2", Domain: stringPtr("b.example.com")},
				{ShortCode: "link1", Domain: stringPtr("b.example.com")},
				{ShortCode: "link2", Domain: stringPtr("a.example.com")},
				{ShortCode: "link1", Domain: stringPtr("a.example.com")},
			},
			want: []string{"link1", "link2", "link1", "link2"},
		},
		{
			name:     "domain,path - with nil domains",
			listSort: "domain,path",
			input: []shlink.ShortURL{
				{ShortCode: "link2", Domain: stringPtr("example.com")},
				{ShortCode: "link1", Domain: nil},
				{ShortCode: "link3", Domain: nil},
			},
			want: []string{"link1", "link3", "link2"},
		},
		{
			name:     "path,domain - sort by path primary",
			listSort: "path,domain",
			input: []shlink.ShortURL{
				{ShortCode: "zebra", Domain: stringPtr("a.example.com")},
				{ShortCode: "apple", Domain: stringPtr("z.example.com")},
				{ShortCode: "middle", Domain: stringPtr("m.example.com")},
			},
			want: []string{"apple", "middle", "zebra"},
		},
		{
			name:     "path,domain - sort by domain secondary",
			listSort: "path,domain",
			input: []shlink.ShortURL{
				{ShortCode: "link", Domain: stringPtr("z.example.com")},
				{ShortCode: "link", Domain: stringPtr("a.example.com")},
				{ShortCode: "link", Domain: stringPtr("m.example.com")},
			},
			want: []string{"link", "link", "link"}, // sorted a, m, z by domain
		},
		{
			name:     "empty listSort defaults to domain,path",
			listSort: "",
			input: []shlink.ShortURL{
				{ShortCode: "link1", Domain: stringPtr("z.example.com")},
				{ShortCode: "link2", Domain: stringPtr("a.example.com")},
			},
			want: []string{"link2", "link1"},
		},
		{
			name:     "empty slice",
			listSort: "domain,path",
			input:    []shlink.ShortURL{},
			want:     []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid modifying test input
			urls := make([]shlink.ShortURL, len(tt.input))
			copy(urls, tt.input)

			sortShortURLs(urls, tt.listSort)

			// Extract shortCodes to verify order
			got := make([]string, len(urls))
			for i, url := range urls {
				got[i] = url.ShortCode
			}

			if len(got) != len(tt.want) {
				t.Errorf("sortShortURLs() length = %d, want %d", len(got), len(tt.want))
				return
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("sortShortURLs() position %d = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}
