package exporter

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"github.com/fbahesna/lead-hunter/internal/checker"
	"github.com/fbahesna/lead-hunter/internal/scraper"
)

func TestExport(t *testing.T) {
	// Create a temporary directory for test output
	tmpDir := t.TempDir()

	results := []checker.Result{
		{
			Business: scraper.Business{
				Name:    "CV Maju Jaya",
				Address: "Surabaya",
				Phone:   "08123",
				Website: "",
			},
			Status: checker.NoWebsite,
		},
		{
			Business: scraper.Business{
				Name:    "CV Abadi",
				Address: "Surabaya",
				Phone:   "08122",
				Website: "https://example.com",
			},
			Status: checker.HasWebsite,
		},
	}

	outputPath, err := Export(results, "CV Kontraktor", "Surabaya", tmpDir)
	if err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Fatalf("Export() file not created at %s", outputPath)
	}

	// Verify filename pattern
	base := filepath.Base(outputPath)
	if base != "leads-cv-kontraktor-surabaya.csv" {
		t.Errorf("Export() filename = %s, want leads-cv-kontraktor-surabaya.csv", base)
	}

	// Read and verify CSV content
	file, err := os.Open(outputPath)
	if err != nil {
		t.Fatalf("failed to open exported file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to read CSV: %v", err)
	}

	// Header + 2 data rows
	if len(records) != 3 {
		t.Fatalf("Export() wrote %d records, want 3", len(records))
	}

	// Verify header
	expectedHeader := []string{"name", "address", "phone", "website", "status"}
	for i, h := range expectedHeader {
		if records[0][i] != h {
			t.Errorf("header[%d] = %q, want %q", i, records[0][i], h)
		}
	}

	// Verify first data row (NO_WEBSITE)
	if records[1][0] != "CV Maju Jaya" {
		t.Errorf("row 1 name = %q, want %q", records[1][0], "CV Maju Jaya")
	}
	if records[1][4] != "NO_WEBSITE" {
		t.Errorf("row 1 status = %q, want %q", records[1][4], "NO_WEBSITE")
	}

	// Verify second data row (HAS_WEBSITE)
	if records[2][4] != "HAS_WEBSITE" {
		t.Errorf("row 2 status = %q, want %q", records[2][4], "HAS_WEBSITE")
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "Surabaya", want: "surabaya"},
		{input: "New York", want: "new-york"},
		{input: "São Paulo", want: "s-o-paulo"},
		{input: "  spaces  ", want: "spaces"},
		{input: "special!@#chars", want: "special-chars"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeFilename(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
