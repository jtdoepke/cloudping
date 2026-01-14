package output

import (
	"encoding/json"
	"io"

	"github.com/jtdoepke/cloudping/internal/ping"
)

// JSONFormatter formats results as JSON.
type JSONFormatter struct {
	w      io.Writer
	indent bool
}

// NewJSONFormatter creates a new JSON formatter.
func NewJSONFormatter(cfg Config) *JSONFormatter {
	return &JSONFormatter{
		w:      cfg.Writer,
		indent: true,
	}
}

// Format outputs the results as JSON.
func (f *JSONFormatter) Format(results ping.Results) error {
	encoder := json.NewEncoder(f.w)
	if f.indent {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(results)
}
