package provider

// QiniuProvider implements the Provider interface for Qiniu Cloud Kodo.
type QiniuProvider struct{}

// NewQiniuProvider creates a new Qiniu Cloud provider.
func NewQiniuProvider() *QiniuProvider {
	return &QiniuProvider{}
}

func (p *QiniuProvider) Name() string          { return "Qiniu Cloud" }
func (p *QiniuProvider) ID() string            { return "qiniu" }
func (p *QiniuProvider) SupportsRegions() bool { return true }

func (p *QiniuProvider) Regions() []Region {
	// Qiniu has fixed endpoints per region, not following the typical pattern
	return []Region{
		{Code: "z0", Name: "East China (Hangzhou)", Endpoint: "https://iovip.qbox.me/"},
		{Code: "z1", Name: "North China (Beijing)", Endpoint: "https://iovip-z1.qbox.me/"},
		{Code: "z2", Name: "South China (Guangzhou)", Endpoint: "https://iovip-z2.qbox.me/"},
		{Code: "na0", Name: "North America", Endpoint: "https://iovip-na0.qbox.me/"},
		{Code: "as0", Name: "Southeast Asia (Singapore)", Endpoint: "https://iovip-as0.qbox.me/"},
	}
}

func (p *QiniuProvider) BuildEndpoint(region Region) string {
	// Qiniu uses pre-built endpoints
	return region.Endpoint
}
