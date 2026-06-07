package checker

import (
	"testing"

	"github.com/fbahesna/lead-hunter/internal/scraper"
)

func TestDetermineStatus(t *testing.T) {
	tests := []struct {
		name    string
		website string
		want    Status
	}{
		{name: "empty string", website: "", want: NoWebsite},
		{name: "whitespace only", website: "   ", want: NoWebsite},
		{name: "no scheme", website: "example.com", want: NoWebsite},
		{name: "invalid scheme", website: "ftp://example.com", want: NoWebsite},
		{name: "no host", website: "http://", want: NoWebsite},
		{name: "valid http", website: "http://example.com", want: HasWebsite},
		{name: "valid https", website: "https://example.com", want: HasWebsite},
		{name: "valid with path", website: "https://example.com/about", want: HasWebsite},
		{name: "valid with port", website: "https://example.com:8080", want: HasWebsite},
		{name: "just a word", website: "notaurl", want: NoWebsite},
		{name: "mailto", website: "mailto:test@example.com", want: NoWebsite},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := determineStatus(tt.website)
			if got != tt.want {
				t.Errorf("determineStatus(%q) = %v, want %v", tt.website, got, tt.want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	b := scraper.Business{
		Name:    "Test Co",
		Website: "https://example.com",
	}
	result := Check(b)
	if result.Status != HasWebsite {
		t.Errorf("Check() status = %v, want %v", result.Status, HasWebsite)
	}
	if result.Business.Name != b.Name {
		t.Errorf("Check() business name = %v, want %v", result.Business.Name, b.Name)
	}
}

func TestCheckAll(t *testing.T) {
	businesses := []scraper.Business{
		{Name: "A", Website: "https://a.com"},
		{Name: "B", Website: ""},
		{Name: "C", Website: "https://c.com"},
		{Name: "D", Website: "invalid"},
	}

	results := CheckAll(businesses)
	if len(results) != 4 {
		t.Fatalf("CheckAll() returned %d results, want 4", len(results))
	}

	expected := []Status{HasWebsite, NoWebsite, HasWebsite, NoWebsite}
	for i, r := range results {
		if r.Status != expected[i] {
			t.Errorf("results[%d].Status = %v, want %v", i, r.Status, expected[i])
		}
	}
}

func TestCountWithoutWebsite(t *testing.T) {
	results := []Result{
		{Status: HasWebsite},
		{Status: NoWebsite},
		{Status: NoWebsite},
		{Status: HasWebsite},
		{Status: NoWebsite},
	}

	got := CountWithoutWebsite(results)
	if got != 3 {
		t.Errorf("CountWithoutWebsite() = %d, want 3", got)
	}
}
