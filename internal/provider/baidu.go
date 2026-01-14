package provider

import "fmt"

// BaiduProvider implements the Provider interface for Baidu Cloud BOS.
type BaiduProvider struct{}

// NewBaiduProvider creates a new Baidu Cloud provider.
func NewBaiduProvider() *BaiduProvider {
	return &BaiduProvider{}
}

func (p *BaiduProvider) Name() string          { return "Baidu Cloud" }
func (p *BaiduProvider) ID() string            { return "baidu" }
func (p *BaiduProvider) SupportsRegions() bool { return true }

func (p *BaiduProvider) Regions() []Region {
	return []Region{
		{Code: "bj", Name: "North China (Beijing)"},
		{Code: "gz", Name: "South China (Guangzhou)"},
		{Code: "su", Name: "East China (Suzhou)"},
		{Code: "bd", Name: "North China (Baoding)"},
		{Code: "fwh", Name: "Finance Central (Wuhan)"},
		{Code: "fsh", Name: "Finance East (Shanghai)"},
		{Code: "hkg", Name: "Hong Kong"},
		{Code: "sin", Name: "Singapore"},
	}
}

func (p *BaiduProvider) BuildEndpoint(region Region) string {
	return fmt.Sprintf("https://%s.bcebos.com/", region.Code)
}
