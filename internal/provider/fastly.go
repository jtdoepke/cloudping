package provider

// FastlyProvider implements the Provider interface for Fastly CDN.
type FastlyProvider struct{}

// NewFastlyProvider creates a new Fastly CDN provider.
func NewFastlyProvider() *FastlyProvider {
	return &FastlyProvider{}
}

func (p *FastlyProvider) Name() string          { return "Fastly CDN" }
func (p *FastlyProvider) ID() string            { return "fastly" }
func (p *FastlyProvider) SupportsRegions() bool { return false }

func (p *FastlyProvider) Regions() []Region {
	// Fastly uses anycast, so there's effectively one global endpoint
	return []Region{
		{Code: "global", Name: "Global Edge", Endpoint: "https://www.fastly.com/"},
	}
}

func (p *FastlyProvider) BuildEndpoint(region Region) string {
	return region.Endpoint
}
