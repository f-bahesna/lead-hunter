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

// GoogleMapsProvider scrapes business listings from Google Maps search results.
//
// How it works:
// Google Maps has a web interface at google.com/maps/search/{query}.
// We use Colly to fetch the rendered HTML and extract business cards.
// Each card typically contains: name, address, phone, and website link.
//
// Limitations:
// - Google may throttle or block automated requests.
// - The HTML structure can change without notice.
// - Results are limited to what Google shows on the first few scrolls.
//
// For production use, consider using the official Google Places API
// (paid) for more reliable results.
type GoogleMapsProvider struct{}

// NewGoogleMapsProvider creates a new GoogleMapsProvider.
func NewGoogleMapsProvider() *GoogleMapsProvider {
	return &GoogleMapsProvider{}
}

// Name returns the provider name.
func (g *GoogleMapsProvider) Name() string {
	return "Google Maps"
}

// Search scrapes Google Maps for businesses matching the keyword in the given city.
//
// Design note: Google Maps' rendered HTML is heavily JavaScript-dependent.
// Colly alone (no JS rendering) will get limited results from the static HTML.
// For the MVP, we scrape what's available in the initial HTML response.
// A production version should use a headless browser (e.g., chromedp) or
// the Google Places API for comprehensive results.
func (g *GoogleMapsProvider) Search(ctx context.Context, keyword, city string) ([]Business, error) {
	query := fmt.Sprintf("%s %s", keyword, city)
	searchURL := fmt.Sprintf("https://www.google.com/maps/search/%s", url.PathEscape(query))

	var (
		businesses []Business
		mu         sync.Mutex
		searchErr  error
	)

	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)
	c.SetRequestTimeout(60 * time.Second)

	// Parse business listing elements from the Google Maps results page.
	// Google Maps uses div[role="article"] or similar containers for each result.
	// We try multiple selectors to handle different page layouts.
	c.OnHTML("div.section-result", func(e *colly.HTMLElement) {
		b := Business{
			Name:    strings.TrimSpace(e.ChildText("h3.section-result-title span")),
			Address: strings.TrimSpace(e.ChildText("span.section-result-location")),
			Phone:   strings.TrimSpace(e.ChildText("span.section-result-phone-number span")),
		}

		// Extract website if present
		website := e.ChildAttr("a.section-result-action-icon-container", "href")
		if website != "" && strings.HasPrefix(website, "http") {
			b.Website = website
		}

		if b.Name != "" {
			mu.Lock()
			businesses = append(businesses, b)
			mu.Unlock()
		}
	})

	// Alternative selector: Google sometimes uses a different layout
	c.OnHTML("div[jsaction] a[aria-label]", func(e *colly.HTMLElement) {
		label := e.Attr("aria-label")
		if label == "" {
			return
		}

		b := Business{
			Name: strings.TrimSpace(label),
		}

		// Try to extract additional info from sibling/parent elements
		parent := e.DOM.Parent()
		if parent != nil {
			// Look for address text
			addrText := parent.Find("div[class*='address'], span[class*='address']").Text()
			if addrText != "" {
				b.Address = strings.TrimSpace(addrText)
			}

			// Look for phone
			phoneText := parent.Find("div[class*='phone'], span[class*='phone']").Text()
			if phoneText != "" {
				b.Phone = strings.TrimSpace(phoneText)
			}
		}

		if b.Name != "" {
			mu.Lock()
			// Deduplicate by name
			for _, existing := range businesses {
				if existing.Name == b.Name {
					mu.Unlock()
					return
				}
			}
			businesses = append(businesses, b)
			mu.Unlock()
		}
	})

	c.OnError(func(r *colly.Response, err error) {
		searchErr = fmt.Errorf("scraping failed (status %d): %w", r.StatusCode, err)
	})

	// Respect context cancellation and set standard browser headers
	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
		r.Headers.Set("Accept-Language", "en-US,en;q=0.9")
		r.Headers.Set("Sec-Ch-Ua", "\"Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"")
		r.Headers.Set("Sec-Ch-Ua-Mobile", "?0")
		r.Headers.Set("Sec-Ch-Ua-Platform", "\"macOS\"")
		r.Headers.Set("Sec-Fetch-Dest", "document")
		r.Headers.Set("Sec-Fetch-Mode", "navigate")
		r.Headers.Set("Sec-Fetch-Site", "none")
		r.Headers.Set("Sec-Fetch-User", "?1")
		r.Headers.Set("Upgrade-Insecure-Requests", "1")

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
