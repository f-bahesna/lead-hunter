# Lead Hunter

CLI tool for website agencies to find potential clients — businesses that don't have a website yet.

## What It Does

1. Searches business directories for companies matching a keyword and city
2. Checks which businesses lack a website
3. Exports results to CSV for sales follow-up

## Installation

### Prerequisites

- Go 1.24+

### Build from Source

```bash
git clone https://github.com/fbahesna/lead-hunter.git
cd lead-hunter
go build -o lead-hunter .
```

Or install directly:

```bash
go install github.com/fbahesna/lead-hunter@latest
```

## Usage

### Basic Search

```bash
./lead-hunter search --keyword "CV Kontraktor" --city "Surabaya"
```

### With Different Provider

```bash
./lead-hunter search \
  --keyword "Toko Bangunan" \
  --city "Jakarta" \
  --provider yellowpages
```

### Custom Output Directory

```bash
./lead-hunter search \
  --keyword "Bengkel" \
  --city "Bandung" \
  --output ./results
```

### Short Flags

```bash
./lead-hunter search -k "CV Kontraktor" -c "Surabaya" -p google -o ./output
```

### Expected Output

```
Searching businesses using Google Maps...
Found: 53

Checking websites...
Processed: 53

Exporting CSV...
Done.

Found 53 businesses
Businesses without website: 31

Exported:
output/leads-surabaya-20260607-090000.csv
```

## CSV Format

```csv
name,address,phone,website,status
CV Maju Jaya,Surabaya,08123,,NO_WEBSITE
CV Karya Beton,Sidoarjo,08111,,NO_WEBSITE
CV Abadi,Surabaya,08122,https://example.com,HAS_WEBSITE
```

### Status Values

| Status | Meaning |
|--------|---------|
| `HAS_WEBSITE` | Business has a valid website URL |
| `NO_WEBSITE` | Website is empty, missing, or invalid |

## Providers

| Provider | Flag | Description |
|----------|------|-------------|
| Google Maps | `--provider google` | Scrapes Google Maps search results (default) |
| Yellow Pages | `--provider yellowpages` | Scrapes yellowpages.co.id |

> **Note:** Google Maps scraping returns limited results without JavaScript rendering. For production use, consider integrating the Google Places API or using a headless browser. The Yellow Pages provider may give better results for Indonesian businesses.

## Project Structure

```
lead-hunter/
├── cmd/
│   ├── root.go          # Root Cobra command
│   └── search.go        # Search subcommand
├── internal/
│   ├── scraper/
│   │   ├── scraper.go   # Provider interface & orchestrator
│   │   ├── google.go    # Google Maps scraper
│   │   └── yellowpages.go # Yellow Pages scraper
│   ├── checker/
│   │   ├── checker.go   # Website status checker
│   │   └── checker_test.go
│   └── exporter/
│       ├── exporter.go  # CSV exporter
│       └── exporter_test.go
├── output/              # Generated CSV files
├── main.go
├── go.mod
└── README.md
```

## Architecture

The application follows a simple pipeline pattern:

```
Search (Scraper) → Check (Checker) → Export (Exporter)
```

- **Scraper**: Pluggable provider interface. Add new data sources by implementing the `Provider` interface.
- **Checker**: Validates URLs to determine `HAS_WEBSITE` or `NO_WEBSITE` status.
- **Exporter**: Generates timestamped CSV files with automatic directory creation.

## Running Tests

```bash
go test ./... -v
```

## License

Internal use only.
