package scraper

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
)

// YellowPagesProvider scrapes business listings from yellowpages.co.id.
//
// This is a more reliable source for Indonesian business data compared to
// Google Maps scraping, as the HTML structure is simpler and more predictable.
// YellowPages Indonesia provides structured business directory listings
// with name, address, phone, and website fields.
type YellowPagesProvider struct{}

// NewYellowPagesProvider creates a new YellowPagesProvider.
func NewYellowPagesProvider() *YellowPagesProvider {
	return &YellowPagesProvider{}
}

// Name returns the provider name.
func (y *YellowPagesProvider) Name() string {
	return "Yellow Pages Indonesia"
}

// Search scrapes Yellow Pages Indonesia for businesses matching the keyword in the given city.
func (y *YellowPagesProvider) Search(ctx context.Context, keyword, city string) ([]Business, error) {
	query := fmt.Sprintf("%s %s", keyword, city)
	searchURL := fmt.Sprintf("https://www.yellowpages.co.id/cari/%s", url.PathEscape(query))

	var (
		businesses []Business
		mu         sync.Mutex
		searchErr  error
	)

	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)
	c.SetRequestTimeout(60 * time.Second)

	// Parse business listing cards from Yellow Pages search results.
	// Each business is typically in a card with class "listing-card" or similar.
	c.OnHTML("div.search-result, div.listing-card, div.company-list", func(e *colly.HTMLElement) {
		b := Business{
			Name:    strings.TrimSpace(e.ChildText("h2 a, h3 a, .company-name")),
			Address: strings.TrimSpace(e.ChildText(".address, .company-address, .listing-address")),
			Phone:   strings.TrimSpace(e.ChildText(".phone, .company-phone, .listing-phone")),
		}

		// Extract website if present
		website := e.ChildAttr("a.website, a[data-type='website']", "href")
		if website != "" && strings.HasPrefix(website, "http") {
			b.Website = website
		}

		if b.Name != "" {
			mu.Lock()
			businesses = append(businesses, b)
			mu.Unlock()
		}
	})

	// Follow pagination links to get more results
	c.OnHTML("a.next-page, a[rel='next'], .pagination a:last-child", func(e *colly.HTMLElement) {
		nextURL := e.Attr("href")
		if nextURL != "" {
			// Limit pagination to avoid excessive scraping in MVP
			if len(businesses) < 200 {
				if err := e.Request.Visit(nextURL); err != nil {
					// Non-fatal: just stop paginating
					_ = err
				}
			}
		}
	})

	c.OnError(func(r *colly.Response, err error) {
		searchErr = fmt.Errorf("scraping failed (status %d): %w", r.StatusCode, err)
	})

	c.OnRequest(func(r *colly.Request) {
		if ctx.Err() != nil {
			r.Abort()
		}
	})

	if err := c.Visit(searchURL); err != nil {
		return nil, fmt.Errorf("failed to visit %s: %w", searchURL, err)
	}

	if searchErr != nil {
		return nil, searchErr
	}

	return businesses, nil
}
