// SPDX-License-Identifier: GPL-3.0-only
package output

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/ginsys/goshlink/internal/shlink"
	"golang.org/x/term"
)

// OutputMode represents the output format
type OutputMode string

const (
	ModePlain OutputMode = "plain"
	ModeJSON  OutputMode = "json"
)

// DefaultMode returns the default output mode based on TTY detection
func DefaultMode() OutputMode {
	if term.IsTerminal(int(os.Stdout.Fd())) {
		return ModePlain
	}
	return ModeJSON
}

// ParseMode parses an output mode string
func ParseMode(s string) (OutputMode, error) {
	switch strings.ToLower(s) {
	case "plain":
		return ModePlain, nil
	case "json":
		return ModeJSON, nil
	default:
		return "", fmt.Errorf("invalid output mode: %s (must be 'plain' or 'json')", s)
	}
}

// PrintCreate outputs a single short URL
func PrintCreate(mode OutputMode, shortURL *shlink.ShortURL) error {
	switch mode {
	case ModePlain:
		return printCreatePlain(shortURL)
	case ModeJSON:
		return printCreateJSON(shortURL)
	default:
		return fmt.Errorf("unknown output mode: %s", mode)
	}
}

// PrintList outputs a list of short URLs
func PrintList(mode OutputMode, shortURLs []shlink.ShortURL, listSort string) error {
	switch mode {
	case ModePlain:
		return printListPlain(shortURLs, listSort)
	case ModeJSON:
		return printListJSON(shortURLs, listSort)
	default:
		return fmt.Errorf("unknown output mode: %s", mode)
	}
}

// printCreatePlain prints a single short URL in plain format
func printCreatePlain(shortURL *shlink.ShortURL) error {
	domain := getDomain(shortURL.Domain)
	path := shortURL.ShortCode

	// Print header
	fmt.Printf("%-20s %-20s %-40s %s\n", "DOMAIN", "PATH", "SHORT_URL", "LONG_URL")
	fmt.Printf("%-20s %-20s %-40s %s\n", domain, path, shortURL.ShortURL, shortURL.LongURL)

	return nil
}

// printCreateJSON prints a single short URL in JSON format
func printCreateJSON(shortURL *shlink.ShortURL) error {
	data, err := json.MarshalIndent(shortURL, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// printListPlain prints a list of short URLs in plain table format
func printListPlain(shortURLs []shlink.ShortURL, listSort string) error {
	// Sort according to config
	sortShortURLs(shortURLs, listSort)

	// Print header
	fmt.Printf("%-20s %-20s %-40s %s\n", "DOMAIN", "PATH", "SHORT_URL", "LONG_URL")

	// Print rows
	for _, su := range shortURLs {
		domain := getDomain(su.Domain)
		path := su.ShortCode
		fmt.Printf("%-20s %-20s %-40s %s\n", domain, path, su.ShortURL, su.LongURL)
	}

	return nil
}

// printListJSON prints a list of short URLs in JSON format
func printListJSON(shortURLs []shlink.ShortURL, listSort string) error {
	// Sort for deterministic output
	sortShortURLs(shortURLs, listSort)

	data, err := json.MarshalIndent(shortURLs, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// sortShortURLs sorts according to the listSort configuration
// Supports: "domain,path" (default), "path,domain"
func sortShortURLs(shortURLs []shlink.ShortURL, listSort string) {
	// Default to "domain,path" if empty
	if listSort == "" {
		listSort = "domain,path"
	}

	sort.Slice(shortURLs, func(i, j int) bool {
		if listSort == "path,domain" {
			// Sort by path (shortCode) first, then domain
			if shortURLs[i].ShortCode != shortURLs[j].ShortCode {
				return shortURLs[i].ShortCode < shortURLs[j].ShortCode
			}
			return getDomain(shortURLs[i].Domain) < getDomain(shortURLs[j].Domain)
		}

		// Default: "domain,path"
		domainI := getDomain(shortURLs[i].Domain)
		domainJ := getDomain(shortURLs[j].Domain)
		if domainI != domainJ {
			return domainI < domainJ
		}
		return shortURLs[i].ShortCode < shortURLs[j].ShortCode
	})
}

// getDomain returns the domain string, handling nil pointer
func getDomain(domain *string) string {
	if domain == nil {
		return ""
	}
	return *domain
}
