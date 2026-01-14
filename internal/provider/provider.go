// Package provider defines the interface for cloud providers and common types.
package provider

// Region represents a cloud region or edge location.
type Region struct {
	Code     string // Region code (e.g., "us-east-1", "ap-southeast-1")
	Name     string // Human-readable name (e.g., "US East (N. Virginia)")
	Endpoint string // Pre-built endpoint URL (used for CDNs with fixed endpoints)
}

// Provider defines the interface that all cloud providers must implement.
type Provider interface {
	// Name returns the provider's display name.
	Name() string

	// ID returns a unique identifier for the provider (used in CLI flags).
	ID() string

	// Regions returns all available regions for this provider.
	Regions() []Region

	// BuildEndpoint constructs the ping endpoint URL for a region.
	// For providers with pre-built endpoints in Region.Endpoint, this returns that value.
	BuildEndpoint(region Region) string

	// SupportsRegions returns true if the provider has distinct regions.
	// Returns false for CDNs that use anycast (single global endpoint).
	SupportsRegions() bool
}
