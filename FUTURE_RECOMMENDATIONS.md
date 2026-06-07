# Future Recommendations for Lead Hunter

This document serves as a guide for future development, specifically for AI agents or developers resuming work on the `lead-hunter` project. 

The initial MVP uses `Colly` for static HTML scraping. However, Google Maps actively blocks static scrapers without JavaScript rendering (returning bot-protection pages or 0 results). To make Google Maps scraping reliable, the system must be upgraded using one of the following approaches.

---

## Option 1: Switch to a Headless Browser (Recommended for Scraping)

Instead of using Colly, use a headless browser that can execute JavaScript and bypass basic bot detection by rendering the actual page.

**Libraries to use:**
- [chromedp/chromedp](https://github.com/chromedp/chromedp) (Pure Go, no external dependencies other than Chrome being installed)
- [playwright-go](https://github.com/playwright-community/playwright-go) (Very reliable, widely used for modern scraping)

**Implementation Steps:**
1. Create a new file `internal/scraper/google_headless.go`.
2. Implement the `scraper.Provider` interface.
3. Use `chromedp` to navigate to `https://www.google.com/maps/search/{keyword}+{city}`.
4. Add wait logic: `chromedp.WaitVisible('div[role="article"]')` to ensure the results are loaded via JS.
5. Extract the text from the rendered DOM elements using JavaScript evaluation or DOM queries.
6. Register the new provider in `cmd/search.go` (e.g., `--provider google-headless`).

**Pros:** Free, gets the exact data a real user sees.
**Cons:** Slower than static scraping, requires Chrome to be installed on the machine running the CLI.

---

## Option 2: Use an API Service (Recommended for Production)

If this tool becomes a critical business operation, web scraping will always be a cat-and-mouse game with Google. Using an API is the only 100% reliable method.

**APIs to consider:**
1. **Google Places API (Official)**
   - Use the Text Search endpoint.
   - Extremely reliable, but costs money after the free tier ($200/month free credit).
   
2. **SerpApi (Google Maps endpoint)**
   - A third-party scraping API that handles the proxies, JS rendering, and captchas for you.
   - Returns clean JSON.

**Implementation Steps:**
1. Create a new file `internal/scraper/google_api.go`.
2. Implement the `scraper.Provider` interface.
3. Read an API key from environment variables (e.g., `os.Getenv("GOOGLE_API_KEY")`).
4. Make a standard HTTP GET request to the API endpoint and unmarshal the JSON response into the `[]scraper.Business` slice.
5. Register the provider in `cmd/search.go`.

**Pros:** 100% reliable, fast, no captchas, no heavy browser dependencies.
**Cons:** Requires API keys and eventually costs money at scale.

---

## Architecture Note for Future Agents

The system was designed with a `Provider` interface specifically to support these upgrades. You do **not** need to rewrite the CLI, the Checker, or the Exporter. 

To add these features:
1. Write the new provider in the `internal/scraper/` package.
2. Ensure it satisfies `Search(ctx context.Context, keyword, city string) ([]Business, error)`.
3. Add it to the `switch` statement in `cmd/search.go`.
