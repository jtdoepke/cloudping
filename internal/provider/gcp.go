package provider

// GCPProvider implements the Provider interface for GCP Global Load Balancer.
type GCPProvider struct{}

// NewGCPProvider creates a new GCP provider.
func NewGCPProvider() *GCPProvider {
	return &GCPProvider{}
}

func (p *GCPProvider) Name() string          { return "GCP GLB" }
func (p *GCPProvider) ID() string            { return "gcp" }
func (p *GCPProvider) SupportsRegions() bool { return false }

func (p *GCPProvider) Regions() []Region {
	// GCP Global Load Balancer uses anycast
	return []Region{
		{Code: "global", Name: "Global Anycast", Endpoint: "https://www.google.com/"},
	}
}

func (p *GCPProvider) BuildEndpoint(region Region) string {
	return region.Endpoint
}
