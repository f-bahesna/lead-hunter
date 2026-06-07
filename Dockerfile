# Start with a minimal Alpine-based Go image
FROM golang:1.24-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy dependency files and download them
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application as a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o lead-hunter .

# --- Runtime Stage ---
FROM alpine:latest

# Install Chromium for the headless browser scraper
# We also install tzdata and ca-certificates which are useful for web scraping
RUN apk add --no-cache \
    chromium \
    nss \
    freetype \
    harfbuzz \
    ca-certificates \
    tzdata \
    tini

# Set environment variables for chromedp to find the installed Chromium
ENV CHROME_BIN=/usr/bin/chromium-browser
ENV PATH="$PATH:/usr/bin"

# Create a non-root user to run the application (security best practice)
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/lead-hunter .

# Create the output directory so the CLI doesn't fail on permissions if it tries to write here
RUN mkdir -p /app/output

# Use tini as the entrypoint to handle zombie processes (helpful for Chromium)
ENTRYPOINT ["/sbin/tini", "--"]

# Set the default command to run the CLI (this can be overridden by Fly.io args if needed)
CMD ["./lead-hunter"]
