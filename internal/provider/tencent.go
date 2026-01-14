package provider

import "fmt"

// TencentProvider implements the Provider interface for Tencent Cloud COS.
type TencentProvider struct{}

// NewTencentProvider creates a new Tencent Cloud provider.
func NewTencentProvider() *TencentProvider {
	return &TencentProvider{}
}

func (p *TencentProvider) Name() string          { return "Tencent Cloud" }
func (p *TencentProvider) ID() string            { return "tencent" }
func (p *TencentProvider) SupportsRegions() bool { return true }

func (p *TencentProvider) Regions() []Region {
	return []Region{
		// China
		{Code: "ap-guangzhou", Name: "South China (Guangzhou)"},
		{Code: "ap-shanghai", Name: "East China (Shanghai)"},
		{Code: "ap-nanjing", Name: "East China (Nanjing)"},
		{Code: "ap-beijing", Name: "North China (Beijing)"},
		{Code: "ap-chengdu", Name: "Southwest China (Chengdu)"},
		{Code: "ap-chongqing", Name: "Southwest China (Chongqing)"},

		// Asia Pacific
		{Code: "ap-hongkong", Name: "Hong Kong"},
		{Code: "ap-singapore", Name: "Singapore"},
		{Code: "ap-bangkok", Name: "Thailand (Bangkok)"},
		{Code: "ap-mumbai", Name: "India (Mumbai)"},
		{Code: "ap-tokyo", Name: "Japan (Tokyo)"},
		{Code: "ap-seoul", Name: "Korea (Seoul)"},
		{Code: "ap-jakarta", Name: "Indonesia (Jakarta)"},

		// Americas
		{Code: "na-siliconvalley", Name: "US West (Silicon Valley)"},
		{Code: "na-ashburn", Name: "US East (Virginia)"},
		{Code: "na-toronto", Name: "Canada (Toronto)"},
		{Code: "sa-saopaulo", Name: "South America (Sao Paulo)"},

		// Europe
		{Code: "eu-frankfurt", Name: "Europe (Frankfurt)"},
	}
}

func (p *TencentProvider) BuildEndpoint(region Region) string {
	return fmt.Sprintf("https://cos.%s.myqcloud.com/", region.Code)
}
