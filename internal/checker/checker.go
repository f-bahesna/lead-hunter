// Package checker determines whether a business has a valid website.
//
// Design decision: We keep the logic intentionally simple for the MVP.
// A business is classified as NO_WEBSITE if the URL is empty or malformed.
// We do NOT make HTTP requests to verify the site is actually live,
// because that would be slow and unreliable for an MVP.
// A future version could add liveness checks with configurable timeouts.
package checker

import (
	"net/url"
	"strings"

	"github.com/fbahesna/lead-hunter/internal/scraper"
)

// Status represents whether a business has a website.
type Status string

const (
	HasWebsite Status = "HAS_WEBSITE"
	NoWebsite  Status = "NO_WEBSITE"
)

// Result pairs a business with its website status.
type Result struct {
	Business scraper.Business
	Status   Status
}

// Check evaluates a single business and returns its website status.
func Check(b scraper.Business) Result {
	status := determineStatus(b.Website)
	return Result{
		Business: b,
		Status:   status,
	}
}

// CheckAll evaluates all businesses and returns results with website status.
func CheckAll(businesses []scraper.Business) []Result {
	results := make([]Result, 0, len(businesses))
	for _, b := range businesses {
		results = append(results, Check(b))
	}
	return results
}

// CountWithoutWebsite returns the number of businesses without a website.
func CountWithoutWebsite(results []Result) int {
	count := 0
	for _, r := range results {
		if r.Status == NoWebsite {
			count++
		}
	}
	return count
}

// determineStatus checks whether a URL string represents a valid website.
//
// Rules:
// - Empty string → NO_WEBSITE
// - Not a valid URL → NO_WEBSITE
// - Missing scheme (http/https) → NO_WEBSITE
// - Missing host → NO_WEBSITE
// - Otherwise → HAS_WEBSITE
func determineStatus(website string) Status {
	website = strings.TrimSpace(website)

	if website == "" {
		return NoWebsite
	}

	u, err := url.Parse(website)
	if err != nil {
		return NoWebsite
	}

	// Must have a valid scheme and host
	if u.Scheme == "" || u.Host == "" {
		return NoWebsite
	}

	// Only accept http and https schemes
	if u.Scheme != "http" && u.Scheme != "https" {
		return NoWebsite
	}

	return HasWebsite
}
