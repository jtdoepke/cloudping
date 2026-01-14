package provider

import "fmt"

// KingsoftProvider implements the Provider interface for Kingsoft Cloud KS3.
type KingsoftProvider struct{}

// NewKingsoftProvider creates a new Kingsoft Cloud provider.
func NewKingsoftProvider() *KingsoftProvider {
	return &KingsoftProvider{}
}

func (p *KingsoftProvider) Name() string          { return "Kingsoft Cloud" }
func (p *KingsoftProvider) ID() string            { return "kingsoft" }
func (p *KingsoftProvider) SupportsRegions() bool { return true }

func (p *KingsoftProvider) Regions() []Region {
	return []Region{
		// China
		{Code: "cn-beijing", Name: "China (Beijing)"},
		{Code: "cn-shanghai", Name: "China (Shanghai)"},
		{Code: "cn-guangzhou", Name: "China (Guangzhou)"},
		{Code: "cn-qingdao", Name: "China (Qingdao)"},

		// Asia Pacific
		{Code: "cn-hongkong", Name: "Hong Kong"},
		{Code: "ap-singapore", Name: "Singapore"},

		// Europe
		{Code: "ru-moscow", Name: "Russia (Moscow)"},
	}
}

func (p *KingsoftProvider) BuildEndpoint(region Region) string {
	return fmt.Sprintf("https://ks3-%s.ksyuncs.com/", region.Code)
}
