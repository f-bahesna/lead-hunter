// Package scraper provides business search functionality using pluggable providers.
//
// Design decision: We use a Provider interface so different data sources
// (Google Maps, Yellow Pages, custom directories) can be swapped in without
// changing the core search logic. For this MVP, we ship a Google Maps scraper
// via Colly, which is the most accessible source for Indonesian business data.
package scraper

import (
	"context"
	"fmt"
)

// Business represents a single business entity found during a search.
type Business struct {
	Name    string
	Address string
	Phone   string
	Website string
}

// Provider abstracts the data source for business searches.
// Implement this interface to add new scraping backends.
type Provider interface {
	// Search finds businesses matching the given keyword in the specified city.
	// It returns a slice of Business results or an error if the search fails.
	Search(ctx context.Context, keyword, city string) ([]Business, error)

	// Name returns a human-readable name for this provider (used in logs).
	Name() string
}

// Scraper orchestrates business searches using a configured Provider.
type Scraper struct {
	provider Provider
}

// New creates a Scraper with the given provider.
func New(provider Provider) *Scraper {
	return &Scraper{provider: provider}
}

// Search delegates to the configured provider and returns results.
// Returns an error if keyword or city is empty.
func (s *Scraper) Search(ctx context.Context, keyword, city string) ([]Business, error) {
	if keyword == "" {
		return nil, fmt.Errorf("keyword is required")
	}
	if city == "" {
		return nil, fmt.Errorf("city is required")
	}

	return s.provider.Search(ctx, keyword, city)
}
