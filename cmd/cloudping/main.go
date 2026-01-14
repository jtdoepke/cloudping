// cloudping is a CLI tool for measuring network latency to cloud providers.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jtdoepke/cloudping/internal/output"
	"github.com/jtdoepke/cloudping/internal/ping"
	"github.com/jtdoepke/cloudping/internal/provider"
)

var version = "1.0.0"

func main() {
	// Define flags
	allRegions := flag.Bool("all", false, "Show all regions for each provider")
	jsonOutput := flag.Bool("json", false, "Output results as JSON")
	providers := flag.String("providers", "", "Comma-separated list of providers to test (default: all)")
	listProv := flag.Bool("list-providers", false, "List available providers")
	timeout := flag.Duration("timeout", 5*time.Second, "Timeout for each request")
	sourceIP := flag.String("source-ip", "", "Bind to specific source IP address")
	iface := flag.String("interface", "", "Bind to specific network interface")
	showVersion := flag.Bool("version", false, "Show version")
	verbose := flag.Bool("verbose", false, "Show verbose output")

	// Add aliases
	flag.BoolVar(allRegions, "all-regions", false, "Show all regions (alias for -all)")
	flag.BoolVar(showVersion, "v", false, "Show version (alias)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "cloudping - Measure network latency to cloud providers\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s                           # Test all providers, show best region per provider\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --all                     # Show all regions for each provider\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --json                    # Output as JSON\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --providers aws,gcp       # Test only AWS and GCP\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --interface eth1          # Use specific network interface\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --source-ip 10.0.0.50     # Bind to specific source IP\n", os.Args[0])
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("cloudping version %s\n", version)
		os.Exit(0)
	}

	registry := provider.DefaultRegistry()

	if *listProv {
		listProviders(registry)
		os.Exit(0)
	}

	// Filter providers if specified
	if *providers != "" {
		ids := strings.Split(*providers, ",")
		for i, id := range ids {
			ids[i] = strings.TrimSpace(id)
		}
		filtered := provider.FilteredRegistry(registry, ids)
		if filtered.Len() == 0 {
			fmt.Fprintf(os.Stderr, "Error: no valid providers specified\n")
			fmt.Fprintf(os.Stderr, "Use --list-providers to see available providers\n")
			os.Exit(1)
		}
		// Warn about unknown providers
		for _, id := range ids {
			if _, ok := registry.Get(id); !ok {
				fmt.Fprintf(os.Stderr, "Warning: unknown provider '%s'\n", id)
			}
		}
		registry = filtered
	}

	// Validate conflicting options
	if *sourceIP != "" && *iface != "" {
		fmt.Fprintf(os.Stderr, "Error: cannot specify both --source-ip and --interface\n")
		os.Exit(1)
	}

	// Create pinger
	cfg := ping.Config{
		SourceIP:  *sourceIP,
		Interface: *iface,
		Timeout:   *timeout,
	}

	pinger, err := ping.NewPinger(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Calculate overall timeout (per-request timeout * number of regions is too long)
	// Use a reasonable overall timeout
	overallTimeout := *timeout * 3
	ctx, cancel := context.WithTimeout(context.Background(), overallTimeout)
	defer cancel()

	if *verbose {
		fmt.Fprintf(os.Stderr, "Testing %d providers...\n", registry.Len())
	}

	// Execute pings
	results := pinger.PingAllProviders(ctx, registry, *allRegions)

	// Output results
	outputCfg := output.Config{
		Writer:  os.Stdout,
		ShowAll: *allRegions,
		Verbose: *verbose,
	}

	var formatter output.Formatter
	if *jsonOutput {
		formatter = output.NewJSONFormatter(outputCfg)
	} else {
		formatter = output.NewTableFormatter(outputCfg)
	}

	if err := formatter.Format(results); err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
		os.Exit(1)
	}
}

func listProviders(registry *provider.Registry) {
	fmt.Println("\nAvailable providers:")
	fmt.Printf("%-15s %-20s %s\n", "ID", "Name", "Regions")
	fmt.Println(strings.Repeat("-", 55))

	for _, p := range registry.All() {
		regionCount := len(p.Regions())
		regionStr := fmt.Sprintf("%d regions", regionCount)
		if !p.SupportsRegions() {
			regionStr = "global (anycast)"
		}
		fmt.Printf("%-15s %-20s %s\n", p.ID(), p.Name(), regionStr)
	}
}
