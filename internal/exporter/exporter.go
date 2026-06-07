// Package exporter handles CSV file generation for business search results.
//
// Design decision: We use the standard library's encoding/csv package.
// No external dependencies needed for CSV — Go's stdlib handles it well.
// The output directory is created automatically if it doesn't exist.
package exporter

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fbahesna/lead-hunter/internal/checker"
)

// DefaultOutputDir is the default directory for exported CSV files.
const DefaultOutputDir = "output"

// Export writes the checker results to a CSV file.
//
// The filename follows the pattern: leads-{keyword}-{city}.csv
//
// Returns the path to the created CSV file.
func Export(results []checker.Result, keyword string, city string, outputDir string) (string, error) {
	if outputDir == "" {
		outputDir = DefaultOutputDir
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create output directory %q: %w", outputDir, err)
	}

	// Generate filename: leads-{keyword}-{city}.csv
	sanitizedKeyword := sanitizeFilename(keyword)
	sanitizedCity := sanitizeFilename(city)
	filename := fmt.Sprintf("leads-%s-%s.csv", sanitizedKeyword, sanitizedCity)
	filepath := filepath.Join(outputDir, filename)

	// Check if file exists to determine if we need to write header
	fileExists := false
	if _, err := os.Stat(filepath); err == nil {
		fileExists = true
	}

	// Open file in append mode, create if not exists
	file, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to open file %q: %w", filepath, err)
	}
	defer file.Close()

	// Write CSV
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header only if file is new
	if !fileExists {
		header := []string{"name", "address", "phone", "website", "status"}
		if err := writer.Write(header); err != nil {
			return "", fmt.Errorf("failed to write CSV header: %w", err)
		}
	}

	// Write data rows
	for _, r := range results {
		row := []string{
			r.Business.Name,
			r.Business.Address,
			r.Business.Phone,
			r.Business.Website,
			string(r.Status),
		}
		if err := writer.Write(row); err != nil {
			return "", fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	// Check for any buffered write errors
	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("CSV write error: %w", err)
	}

	return filepath, nil
}

// sanitizeFilename converts a string to a safe filename component.
// Replaces spaces and special characters with hyphens, converts to lowercase.
func sanitizeFilename(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return '-'
	}, s)
	// Collapse multiple hyphens
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return strings.Trim(s, "-")
}
