// Package cmd implements the CLI commands for lead-hunter using Cobra.
package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fbahesna/lead-hunter/internal/checker"
	"github.com/fbahesna/lead-hunter/internal/exporter"
	"github.com/fbahesna/lead-hunter/internal/scraper"
	"github.com/spf13/cobra"
)

// searchCmd represents the search command.
//
// Usage:
//
//	lead-hunter search --keyword "CV Kontraktor" --city "Surabaya"
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for businesses and identify those without websites",
	Long: `Search for businesses using a keyword and city, then identify 
which ones do not have a website. Results are exported to CSV.

This helps website agencies find potential contractor companies 
that could benefit from having a website built.`,
	Example: `  lead-hunter search --keyword "CV Kontraktor" --city "Surabaya"
  lead-hunter search --keyword "Toko Bangunan" --city "Jakarta" --provider google-headless
  lead-hunter search -k "Bengkel" -c "Bandung" -o ./results`,
	RunE: runSearch,
}

var (
	keyword   string
	city      string
	provider  string
	outputDir string
)

func init() {
	searchCmd.Flags().StringVarP(&keyword, "keyword", "k", "", "Search keyword (required)")
	searchCmd.Flags().StringVarP(&city, "city", "c", "", "City to search in (required)")
	searchCmd.Flags().StringVarP(&provider, "provider", "p", "google", "Search provider: google, google-headless, yellowpages")
	searchCmd.Flags().StringVarP(&outputDir, "output", "o", exporter.DefaultOutputDir, "Output directory for CSV files")

	// Mark required flags
	_ = searchCmd.MarkFlagRequired("keyword")
	_ = searchCmd.MarkFlagRequired("city")
}

// runSearch is the main execution function for the search command.
func runSearch(cmd *cobra.Command, args []string) error {
	// Validate inputs (belt-and-suspenders — Cobra handles required flags,
	// but we validate again for programmatic callers).
	if keyword == "" {
		return fmt.Errorf("keyword is required: use --keyword or -k")
	}
	if city == "" {
		return fmt.Errorf("city is required: use --city or -c")
	}

	// Select scraping provider
	var searchProvider scraper.Provider
	switch provider {
	case "google":
		searchProvider = scraper.NewGoogleMapsProvider()
	case "google-headless":
		searchProvider = scraper.NewGoogleHeadlessProvider()
	case "yellowpages":
		searchProvider = scraper.NewYellowPagesProvider()
	default:
		return fmt.Errorf("unknown provider %q: use 'google' or 'yellowpages'", provider)
	}

	s := scraper.New(searchProvider)

	// Create a context with a reasonable timeout for scraping
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Step 1: Search businesses
	fmt.Fprintf(os.Stderr, "Searching businesses using %s...\n", searchProvider.Name())

	businesses, err := s.Search(ctx, keyword, city)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Found: %d\n\n", len(businesses))

	if len(businesses) == 0 {
		fmt.Fprintln(os.Stderr, "No businesses found. Try different keywords or a different provider.")
		fmt.Fprintln(os.Stderr, "Tip: Google Maps scraping may return limited results without JS rendering.")
		fmt.Fprintln(os.Stderr, "     Try --provider yellowpages for potentially better results.")
		return nil
	}

	// Step 2: Check websites
	fmt.Fprintln(os.Stderr, "Checking websites...")

	results := checker.CheckAll(businesses)
	noWebsiteCount := checker.CountWithoutWebsite(results)

	fmt.Fprintf(os.Stderr, "Processed: %d\n\n", len(results))

	// Step 3: Export to CSV
	fmt.Fprintln(os.Stderr, "Exporting CSV...")

	csvPath, err := exporter.Export(results, keyword, city, outputDir)
	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}

	// Print summary
	fmt.Fprintf(os.Stderr, "Done.\n\n")
	fmt.Fprintf(os.Stdout, "Found %d businesses\n", len(businesses))
	fmt.Fprintf(os.Stdout, "Businesses without website: %d\n\n", noWebsiteCount)
	fmt.Fprintf(os.Stdout, "Exported:\n%s\n", csvPath)

	return nil
}
