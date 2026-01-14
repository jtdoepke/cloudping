// Package ping provides latency measurement functionality.
package ping

import (
	"time"
)

// PingResult holds the result of a single ping attempt.
type PingResult struct {
	Provider   string        `json:"provider"`
	ProviderID string        `json:"provider_id"`
	Region     string        `json:"region"`
	RegionName string        `json:"region_name"`
	Endpoint   string        `json:"endpoint"`
	Latency    time.Duration `json:"-"`
	LatencyMs  float64       `json:"latency_ms"`
	Error      string        `json:"error,omitempty"`
	Timestamp  time.Time     `json:"timestamp"`
}

// HasError returns true if the ping resulted in an error.
func (r PingResult) HasError() bool {
	return r.Error != ""
}

// ProviderSummary holds the best result for a provider.
type ProviderSummary struct {
	Provider   string       `json:"provider"`
	ProviderID string       `json:"provider_id"`
	BestRegion string       `json:"best_region"`
	RegionName string       `json:"region_name"`
	LatencyMs  float64      `json:"latency_ms"`
	Error      string       `json:"error,omitempty"`
	AllResults []PingResult `json:"all_results,omitempty"`
}

// Results holds all ping results.
type Results struct {
	Summaries  []ProviderSummary `json:"summaries"`
	AllResults []PingResult      `json:"all_results,omitempty"`
	TestedAt   time.Time         `json:"tested_at"`
}
