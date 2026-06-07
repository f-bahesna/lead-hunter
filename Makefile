.PHONY: build test search

# Default values if not provided by the user
keyword ?= CV Kontraktor
city ?= Sidoarjo
provider ?= google-headless

# Build the Go binary
build:
	go build -o lead-hunter .

# Run all unit tests
test:
	go test ./... -v

# Run the search command with dynamic arguments
# Usage: 
#   make search
#   make search keyword="Toko Bangunan" city="Jakarta"
#   make search keyword="Bengkel Motor" city="Bandung" provider="google"
search: build
	./lead-hunter search --keyword "$(keyword)" --city "$(city)" --provider "$(provider)"
