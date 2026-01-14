// Package output provides formatters for displaying ping results.
package output

import (
	"io"

	"github.com/jtdoepke/cloudping/internal/ping"
)

// Formatter defines the interface for output formatting.
type Formatter interface {
	Format(results ping.Results) error
}

// Config holds output configuration.
type Config struct {
	Writer  io.Writer
	ShowAll bool
	Verbose bool
}
