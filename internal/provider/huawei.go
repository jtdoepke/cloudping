package provider

import "fmt"

// HuaweiProvider implements the Provider interface for Huawei Cloud OBS.
type HuaweiProvider struct{}

// NewHuaweiProvider creates a new Huawei Cloud provider.
func NewHuaweiProvider() *HuaweiProvider {
	return &HuaweiProvider{}
}

func (p *HuaweiProvider) Name() string          { return "Huawei Cloud" }
func (p *HuaweiProvider) ID() string            { return "huawei" }
func (p *HuaweiProvider) SupportsRegions() bool { return true }

func (p *HuaweiProvider) Regions() []Region {
	return []Region{
		// China
		{Code: "cn-north-1", Name: "CN North-Beijing1"},
		{Code: "cn-north-4", Name: "CN North-Beijing4"},
		{Code: "cn-north-9", Name: "CN North-Ulanqab"},
		{Code: "cn-east-2", Name: "CN East-Shanghai1"},
		{Code: "cn-east-3", Name: "CN East-Shanghai2"},
		{Code: "cn-south-1", Name: "CN South-Guangzhou"},
		{Code: "cn-southwest-2", Name: "CN Southwest-Guiyang"},

		// Asia Pacific
		{Code: "ap-southeast-1", Name: "AP-Hong Kong"},
		{Code: "ap-southeast-2", Name: "AP-Bangkok"},
		{Code: "ap-southeast-3", Name: "AP-Singapore"},
		{Code: "ap-southeast-4", Name: "AP-Jakarta"},

		// Africa
		{Code: "af-south-1", Name: "AF-Johannesburg"},

		// Latin America
		{Code: "sa-brazil-1", Name: "LA-Sao Paulo"},
		{Code: "la-south-2", Name: "LA-Santiago"},
		{Code: "na-mexico-1", Name: "LA-Mexico City"},

		// Europe
		{Code: "eu-west-0", Name: "EU-Paris"},
		{Code: "eu-west-101", Name: "EU-Dublin"},
	}
}

func (p *HuaweiProvider) BuildEndpoint(region Region) string {
	return fmt.Sprintf("https://obs.%s.myhuaweicloud.com/", region.Code)
}
