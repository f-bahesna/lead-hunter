package scraper

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// GoogleHeadlessProvider scrapes business listings from Google Maps by running a real browser.
//
// This approach successfully bypasses Google's anti-bot mechanisms and allows the page
// to fully render React/JS components before extracting the data.
type GoogleHeadlessProvider struct{}

func NewGoogleHeadlessProvider() *GoogleHeadlessProvider {
	return &GoogleHeadlessProvider{}
}

func (g *GoogleHeadlessProvider) Name() string {
	return "Google Maps (Headless Browser)"
}

func (g *GoogleHeadlessProvider) Search(ctx context.Context, keyword, city string) ([]Business, error) {
	query := fmt.Sprintf("%s %s", keyword, city)
	searchURL := fmt.Sprintf("https://www.google.com/maps/search/%s", url.PathEscape(query))

	// Configure Chrome options. These are especially important for Docker/Fly.io
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),             // Required in Docker
		chromedp.Flag("disable-dev-shm-usage", true),  // Prevents memory issues in Docker
		chromedp.Flag("disable-blink-features", "AutomationControlled"), // Anti-bot bypass
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	// Optionally add a timeout specifically for the browser tasks
	taskCtx, cancelTimeout := context.WithTimeout(taskCtx, 45*time.Second)
	defer cancelTimeout()

	var jsBusinesses []Business

	// Instructions for the browser
	err := chromedp.Run(taskCtx,
		chromedp.Navigate(searchURL),
		// Wait for the results container to load
		chromedp.WaitReady(`div[role="article"]`, chromedp.ByQueryAll),
		// Run a Javascript snippet inside the browser to extract all fields from the DOM
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll('div[role="article"]')).map(el => {
				let a = el.querySelector('a[href*="/maps/place"]');
				let name = a ? a.getAttribute('aria-label') : '';
				
				let website = '';
				let wLink = el.querySelector('a[data-value="Website"]');
				if (wLink) {
					website = wLink.href;
				}

				let text = el.innerText || '';
				let parts = text.split('\n');
				
				let phone = '';
				let address = '';

				for (let i=0; i<parts.length; i++) {
					let p = parts[i].trim();
					// Match common Indonesian phone formats (e.g., 0812-3456-7890, (031) 123456, +62 812-3456)
					let phoneMatch = p.match(/(?:\+62|0\d{2,3}|\(0\d{2,3}\))[ \-\d]{6,15}/);
					if (phoneMatch) {
						// Ensure it's not just an address with a lot of numbers by checking if it's mostly digits
						let digits = phoneMatch[0].replace(/[^0-9]/g, '');
						if (digits.length >= 8) {
							phone = phoneMatch[0].trim();
						}
					}  
					// Match common address keywords
					else if (p.includes('Jl.') || p.includes('Jalan') || p.includes('Raya') || p.includes('No.') || p.includes('Kec.')) {
						if (address === '') {
							address = p;
						} else {
							address += ', ' + p;
						}
					}
				}
				
				return {Name: name, Address: address, Phone: phone, Website: website};
			}).filter(b => b.Name !== '' && !b.Name.includes('Review') && !b.Name.includes('Photo'));
		`, &jsBusinesses),
	)

	if err != nil {
		// If it times out or fails, it might be 0 results or captchas still blocking us.
		return nil, fmt.Errorf("headless scraping failed (make sure Chromium is installed): %w", err)
	}

	// Basic deduplication
	var businesses []Business
	seen := make(map[string]bool)
	for _, b := range jsBusinesses {
		if !seen[b.Name] {
			seen[b.Name] = true
			
			// Clean up any trailing text like " · Close" from the phone
			if idx := strings.Index(b.Phone, " ·"); idx != -1 {
				b.Phone = b.Phone[:idx]
			}
			businesses = append(businesses, b)
		}
	}

	return businesses, nil
}
