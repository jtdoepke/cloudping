package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/jtdoepke/cloudping/internal/ping"
)

// TableFormatter formats results as a human-readable table.
type TableFormatter struct {
	w       io.Writer
	showAll bool
}

// NewTableFormatter creates a new table formatter.
func NewTableFormatter(cfg Config) *TableFormatter {
	return &TableFormatter{
		w:       cfg.Writer,
		showAll: cfg.ShowAll,
	}
}

// Format outputs the results as a table.
func (f *TableFormatter) Format(results ping.Results) error {
	if f.showAll {
		return f.formatAllRegions(results)
	}
	return f.formatSummary(results)
}

func (f *TableFormatter) formatSummary(results ping.Results) error {
	// Header
	fmt.Fprintf(f.w, "\n%-20s %-30s %15s\n", "Provider", "Best Region", "Latency")
	fmt.Fprintf(f.w, "%s\n", strings.Repeat("-", 67))

	// Data rows
	for _, s := range results.Summaries {
		var latencyStr string
		if s.Error != "" {
			latencyStr = "error"
		} else {
			latencyStr = fmt.Sprintf("%.2f ms", s.LatencyMs)
		}
		fmt.Fprintf(f.w, "%-20s %-30s %15s\n", s.Provider, s.RegionName, latencyStr)
	}

	fmt.Fprintf(f.w, "\nTested at: %s\n", results.TestedAt.Format("2006-01-02 15:04:05"))
	return nil
}

func (f *TableFormatter) formatAllRegions(results ping.Results) error {
	for _, summary := range results.Summaries {
		fmt.Fprintf(f.w, "\n%s Regions:\n", summary.Provider)
		fmt.Fprintf(f.w, "%-35s %-25s %15s\n", "Region", "Code", "Latency")
		fmt.Fprintf(f.w, "%s\n", strings.Repeat("-", 77))

		for _, r := range summary.AllResults {
			var latencyStr string
			if r.HasError() {
				// Truncate long error messages
				errMsg := r.Error
				if len(errMsg) > 30 {
					errMsg = errMsg[:27] + "..."
				}
				latencyStr = "error: " + errMsg
			} else {
				latencyStr = fmt.Sprintf("%.2f ms", r.LatencyMs)
			}

			marker := "  "
			if r.Region == summary.BestRegion && !r.HasError() {
				marker = "* " // Mark best region
			}

			fmt.Fprintf(f.w, "%s%-33s %-25s %15s\n", marker, r.RegionName, r.Region, latencyStr)
		}
	}

	fmt.Fprintf(f.w, "\n* = Best region for provider\n")
	fmt.Fprintf(f.w, "Tested at: %s\n", results.TestedAt.Format("2006-01-02 15:04:05"))
	return nil
}
