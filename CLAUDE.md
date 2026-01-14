# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

cloudping is a CLI tool for measuring network latency to cloud provider regions. It performs concurrent HTTP HEAD requests to endpoints across multiple cloud providers and reports latency results.

## Build Commands

```bash
# Build the binary
go build -o cloudping ./cmd/cloudping

# Run tests
go test -v ./...

# Run vet
go vet ./...

# Build with version
go build -ldflags="-s -w -X main.version=1.0.0" -o cloudping ./cmd/cloudping

# Build static binary for Linux (glibc 2.12 compatible)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o cloudping_linux_amd64 ./cmd/cloudping
```

### Docker Build

The Dockerfile uses CentOS 6 for glibc 2.12 compatibility with older systems.

```bash
# Build release image
docker build --target release -t cloudping .

# Run tests in Docker
docker build --target test -t cloudping-test .
```

## Architecture

### Package Structure

- `cmd/cloudping/` - CLI entry point with flag parsing
- `internal/provider/` - Cloud provider definitions and region data
- `internal/ping/` - HTTP-based latency measurement engine
- `internal/output/` - Result formatters (table and JSON)

### Key Interfaces

**Provider** (`internal/provider/provider.go`): All cloud providers implement this interface:
- `Name()`, `ID()` - Provider identification
- `Regions()` - Returns available regions
- `BuildEndpoint(region)` - Constructs the ping URL
- `SupportsRegions()` - False for anycast CDNs

**Formatter** (`internal/output/output.go`): Output formatters implement this interface:
- `Format(results)` - Renders results to the configured writer

### Data Flow

1. `main.go` parses flags and creates a filtered `Registry` of providers
2. `Pinger.PingAllProviders()` concurrently pings all regions for all providers
3. Results are aggregated into `ProviderSummary` structs with best region per provider
4. A `Formatter` renders results as either a table or JSON

### Adding a New Provider

1. Create a new file in `internal/provider/` (e.g., `azure.go`)
2. Implement the `Provider` interface
3. Register in `DefaultRegistry()` in `registry.go`

## CLI Usage

```bash
cloudping                           # Test all providers, show best region
cloudping --all                     # Show all regions per provider
cloudping --json                    # JSON output
cloudping --providers aws,gcp       # Test specific providers
cloudping --interface eth1          # Bind to network interface
cloudping --source-ip 10.0.0.50     # Bind to source IP
cloudping --list-providers          # List available providers
```
